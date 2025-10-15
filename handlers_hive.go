package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hivemindd/hive-service/internal/model"
	"github.com/hivemindd/kit/auth"
	"github.com/hivemindd/kit/errorsx"
	"github.com/hivemindd/kit/ginutil"

	honeycombModel "github.com/hivemindd/kit/honeycomb/model"

	"go.uber.org/zap"
)

const maxImageFileSize = 5 << 20 // 5 MB

func (s *Service) Health(c *gin.Context) {
	ginutil.JSON(c, nil, "Success")
}

func (s *Service) CreateHive(c *gin.Context) {
	ctx := c.Request.Context()

	if auth.GetClaims(c).OnboardingStatus == "engaged" {
		ginutil.JSONError(c, http.StatusBadRequest, nil, "you need to complete your onboarding to create a hive")
		return
	}

	req, err := setCreateHiveArgs(c, ginutil.UserIDFromJWT(c))
	if err != nil {
		ginutil.JSONError(c, http.StatusBadRequest, nil, "%s", err.Error())
		return
	}
	hiveID, err := s.HiveService.CreateHive(ctx, *req)
	if err != nil {
		errMsg := "failed to create hive"
		s.Logger.Error(errMsg, zap.Error(err))
		errorsx.HandleError(c, err)
		return
	}

	ginutil.JSON(c, HiveDocId{DocumentId: hiveID}, "Hive created successfully")
}

func (s *Service) GetHive(c *gin.Context, hiveID string) {
	ctx := c.Request.Context()
	var userID *string

	userIDFromJWT := ginutil.UserIDFromJWT(c)
	if userIDFromJWT != "" {
		userID = &userIDFromJWT
	}

	hive, err := s.HiveService.GetHive(ctx, hiveID, userID)
	if err != nil {
		errMsg := "failed to get hive" + hiveID
		s.Logger.Error(errMsg, zap.Error(err))
		errorsx.HandleError(c, err)
		return
	}
	if hive == nil {
		errMsg := "failed to get hive" + hiveID
		s.Logger.Error(errMsg, zap.Error(err))
		errorsx.HandleError(c, errorsx.NewNotFoundError(err))
		return
	}
	ginutil.JSON(c, convertHiveToHiveResponse(*hive), "Hive fetched successfully")
}

func (s *Service) DeleteHive(c *gin.Context, hiveID string) {
	ctx := c.Request.Context()
	err := s.HiveService.DeleteHive(ctx, hiveID, ginutil.UserIDFromJWT(c))
	if err != nil {
		errMsg := "failed to delete hives"
		s.Logger.Error(errMsg, zap.Error(err))
		errorsx.HandleError(c, err)
		return
	}
	ginutil.JSON(c, nil, "Hive deleted successfully")
}

func (s *Service) UpdateHive(c *gin.Context, hiveID string) {
	ctx := c.Request.Context()

	req, err := setUpdateHiveArgs(c)
	if err != nil {
		ginutil.JSONError(c, http.StatusBadRequest, nil, "%s", err.Error())
		return
	}
	err = s.HiveService.UpdateHive(ctx, hiveID, ginutil.UserIDFromJWT(c), *req)
	if err != nil {
		errMsg := "failed to update hive"
		s.Logger.Error(errMsg, zap.Error(err))
		errorsx.HandleError(c, err)
		return
	}
	userID := ginutil.UserIDFromJWT(c)
	hive, err := s.HiveService.GetHive(ctx, hiveID, &userID)
	if err != nil {
		errMsg := "failed to update hive" + hiveID
		s.Logger.Error(errMsg, zap.Error(err))
		errorsx.HandleError(c, err)
		return
	}

	ginutil.JSON(c, convertHiveToHiveResponse(*hive), "Hive updated successfully")
}

func (s *Service) GetNewHives(c *gin.Context) {
	ctx := c.Request.Context()
	hive, err := s.HiveService.GetNewHives(ctx)
	if err != nil {
		errMsg := "failed to get new hives"
		s.Logger.Error(errMsg, zap.Error(err))
		errorsx.HandleError(c, err)
		return
	}
	if len(hive) == 0 {
		ginutil.JSON(c, []HiveShortResp{}, "No hives found")
		return
	}
	ginutil.JSON(c, convertHiveToHiveShortResponse(hive), "Hives fetched successfully")
}

func (s *Service) GetHiveOptionalRules(c *gin.Context) {
	ctx := c.Request.Context()

	hiveOptionalRules, err := s.HiveService.GetHiveOptionalRules(ctx)
	if err != nil {
		errMsg := "failed to get optional rules"
		s.Logger.Error(errMsg, zap.Error(err))
		errorsx.HandleError(c, err)
		return
	}
	ginutil.JSON(c, convertToHiveOptionalRuleResponse(hiveOptionalRules), "Hive optional rules fetched successfully")
}

func setCreateHiveArgs(c *gin.Context, userID string) (*model.CreateHiveRequest, error) {
	data, err := c.MultipartForm()
	if err != nil {
		return nil, fmt.Errorf("failed to parse req: %w", err)
	}

	name := data.Value["name"]
	if len(name) == 0 {
		return nil, errors.New("empty name")
	}
	if err := validateHiveName(name[0]); err != nil {
		return nil, err
	}
	description := data.Value["description"]
	if len(description) == 0 {
		return nil, errors.New("empty description")
	}
	if err := validateHiveDescription(description[0]); err != nil {
		return nil, err
	}

	status := data.Value["status"]
	if len(status) == 0 {
		return nil, errors.New("empty status")
	}
	var statusModel model.Status
	if status[0] == "public" {
		statusModel = model.StatusPublic
	} else {
		statusModel = model.StatusPrivate
	}

	var mandatoryRulesAccepted = false
	mandatoryRulesAcceptedVal := data.Value["mandatoryRulesAccepted"]
	if len(mandatoryRulesAcceptedVal) > 0 {
		parsed, err := strconv.ParseBool(mandatoryRulesAcceptedVal[0])
		if err != nil {
			return nil, fmt.Errorf("invalid mandatoryRulesAccepted value: %w", err)
		}
		//todo: move this outside the if block and check on mandatoryRulesAccepted value
		if !parsed {
			return nil, errors.New("mandatoryRulesAccepted must be true")
		}
		mandatoryRulesAccepted = parsed
	}

	var optionalRules []string
	if raw := data.Value["optionalRules"]; len(raw) > 0 && raw[0] != "" {
		if err := json.Unmarshal([]byte(raw[0]), &optionalRules); err != nil {
			return nil, fmt.Errorf("invalid optionalRules format: %w", err)
		}
		optionalRules = deduplicateStrings(optionalRules)
	}

	var rules string
	rulesVal := data.Value["rules"]
	if len(rulesVal) > 0 {
		rules = rulesVal[0]
	}

	// Calculate archive date using the shared function
	archiveDate, err := calculateArchiveDate(data)
	if err != nil {
		return nil, err
	}

	var honeycombs []string
	if raw := data.Value["honeycombs"]; len(raw) > 0 && raw[0] != "" {
		if err := json.Unmarshal([]byte(raw[0]), &honeycombs); err != nil {
			return nil, fmt.Errorf("invalid honeycombs format: %w", err)
		}
		honeycombs = deduplicateStrings(honeycombs)
		if len(honeycombs) > 25 {
			return nil, errors.New("honeycombs cannot have more than 25 items")
		}
	}

	var profileImageFile, coverImageFile *multipart.FileHeader
	if file, err := c.FormFile("profileImage"); err == nil {
		if err := validateImageFile(file); err != nil {
			return nil, fmt.Errorf("profileImage validation failed: %w", err)
		}
		profileImageFile = file
	}
	if file, err := c.FormFile("coverImage"); err == nil {
		if err := validateImageFile(file); err != nil {
			return nil, fmt.Errorf("coverImage validation failed: %w", err)
		}
		coverImageFile = file
	}

	var resources *string
	if resourcesValue := data.Value["resources"]; len(resourcesValue) > 0 {
		resources = &resourcesValue[0]
	}

	return &model.CreateHiveRequest{
		Name:                   name[0],
		Description:            description[0],
		Status:                 statusModel,
		ProfileImage:           profileImageFile,
		CoverImage:             coverImageFile,
		MandatoryRulesAccepted: mandatoryRulesAccepted,
		OptionalRules:          optionalRules,
		Rules:                  &rules,
		Resources:              resources,
		CreatedBy:              userID,
		Honeycombs:             honeycombs,
		ArchiveDate:            archiveDate,
	}, nil
}

func convertHiveToHiveResponse(hive model.HiveResponse) Hive {
	var autoArchiveDuration HiveAutoArchiveDuration
	if hive.AutoArchiveDuration != nil {
		autoArchiveDuration = HiveAutoArchiveDuration(*hive.AutoArchiveDuration)
	}
	var autoArchiveAfter int64
	if hive.AutoArchiveAfter != nil {
		autoArchiveAfter = *hive.AutoArchiveAfter
	}
	return Hive{
		DocumentId:               hive.DocumentID,
		Name:                     hive.Name,
		Description:              hive.Description,
		ProfileImageURL:          hive.ProfileImageURL,
		Status:                   HiveStatus(hive.Status),
		CoverImageURL:            hive.CoverImageURL,
		GradientBackgroundColors: hive.GradientBackgroundColors,
		MandatoryRulesAccepted:   hive.MandatoryRulesAccepted,
		OptionalRules:            convertToHiveOptionalRuleResponse(hive.OptionalRules),
		Rules:                    hive.Rules,
		Resources:                hive.Resources,
		TotalMembers:             hive.TotalMembers,
		IsFollowing:              hive.IsFollowing,
		IsCreator:                hive.IsCreator,
		CreatedAt:                hive.CreatedAt,
		AutoArchiveAfter:         autoArchiveAfter,
		AutoArchiveDuration:      autoArchiveDuration,
		Honeycombs:               convertToHoneycombsResp(hive.Honeycombs),
	}
}

func convertToHoneycombsResp(hc []honeycombModel.Honeycomb) []string {
	result := make([]string, len(hc))
	for i, h := range hc {
		result[i] = h.Name
	}
	return result
}

func convertToHiveOptionalRuleResponse[T interface {
	model.HiveOptionalRuleResponse | model.HiveOptionalRule
}](rules []T) []HiveOptionalRule {
	result := make([]HiveOptionalRule, len(rules))
	for i, r := range rules {
		switch rule := any(r).(type) {
		case model.HiveOptionalRuleResponse:
			var selected bool
			if rule.Selected != nil {
				selected = *rule.Selected
			}
			result[i] = HiveOptionalRule{
				DocumentId:  rule.DocumentID,
				Name:        rule.Name,
				Description: rule.Description,
				Selected:    selected,
			}
		case model.HiveOptionalRule:
			result[i] = HiveOptionalRule{
				DocumentId:  rule.DocumentID,
				Name:        rule.Name,
				Description: rule.Description,
				Selected:    false,
			}
		}
	}
	return result
}

func setUpdateHiveArgs(c *gin.Context) (*model.UpdateHiveRequest, error) {
	data, err := c.MultipartForm()
	if err != nil {
		return nil, fmt.Errorf("failed to parse req: %w", err)
	}

	var name, description, resources *string
	if len(data.Value["name"]) > 0 {
		if err := validateHiveName(data.Value["name"][0]); err != nil {
			return nil, err
		}
		name = &data.Value["name"][0]
	}

	if len(data.Value["description"]) > 0 {
		if err := validateHiveDescription(data.Value["description"][0]); err != nil {
			return nil, err
		}
		description = &data.Value["description"][0]
	}

	var statusModel *model.Status
	if len(data.Value["status"]) > 0 {
		if data.Value["status"][0] == "public" {
			status := model.StatusPublic
			statusModel = &status
		} else {
			status := model.StatusPrivate
			statusModel = &status
		}
	}

	var optionalRules *[]string
	if raw, ok := data.Value["optionalRules"]; ok { // field was sent
		// Expect JSON array, e.g. [] or ["a","b"]
		var tmp []string
		if err := json.Unmarshal([]byte(raw[0]), &tmp); err != nil {
			return nil, fmt.Errorf("invalid optionalRules format: %w", err)
		}
		tmp = deduplicateStrings(tmp)
		optionalRules = &tmp // may point to empty slice
	}

	var rules *string
	if rulesVal := data.Value["rules"]; len(rulesVal) > 0 {
		rules = &rulesVal[0]
	}

	var profileImageFile, coverImageFile *multipart.FileHeader
	if file, err := c.FormFile("profileImage"); err == nil {
		if err := validateImageFile(file); err != nil {
			return nil, fmt.Errorf("profileImage validation failed: %w", err)
		}
		profileImageFile = file
	}
	if file, err := c.FormFile("coverImage"); err == nil {
		if err := validateImageFile(file); err != nil {
			return nil, fmt.Errorf("coverImage validation failed: %w", err)
		}
		coverImageFile = file
	}

	if values, exists := data.Value["resources"]; exists && len(values) > 0 {
		var resourcesObj map[string]interface{}
		if err := json.Unmarshal([]byte(values[0]), &resourcesObj); err != nil {
			return nil, fmt.Errorf("invalid resources format, expected JSON object: %w", err)
		}
		resources = &values[0]
	}

	var honeycombs *[]string
	if raw := data.Value["honeycombs"]; len(raw) > 0 && raw[0] != "" {
		var honeycombsSlice []string
		if err := json.Unmarshal([]byte(raw[0]), &honeycombsSlice); err != nil {
			return nil, fmt.Errorf("invalid honeycombs format: %w", err)
		}
		honeycombsSlice = deduplicateStrings(honeycombsSlice)
		if len(honeycombsSlice) > 25 {
			return nil, errors.New("honeycombs cannot have more than 25 items")
		}
		honeycombs = &honeycombsSlice
	}

	archiveDate, err := calculateArchiveDate(data)
	if err != nil {
		return nil, err
	}

	return &model.UpdateHiveRequest{
		Name:          name,
		Description:   description,
		Status:        statusModel,
		ProfileImage:  profileImageFile,
		CoverImage:    coverImageFile,
		OptionalRules: optionalRules,
		Rules:         rules,
		Resources:     resources,
		Honeycombs:    honeycombs,
		ArchiveDate:   archiveDate,
	}, nil
}

func validateHiveName(name string) error {
	if len(name) < 5 || len(name) > 30 {
		return errors.New("name must be between 5 and 30 characters")
	}
	matched, _ := regexp.MatchString("^[a-zA-Z0-9_-]+$", name)
	if !matched {
		return errors.New("name must match pattern ^[a-zA-Z0-9_-]+$")
	}
	return nil
}

func validateHiveDescription(description string) error {
	if len(description) < 50 || len(description) > 250 {
		return errors.New("description must be between 50 and 250 characters")
	}
	return nil
}

func calculateArchiveDate(data *multipart.Form) (*time.Time, error) {
	var autoArchiveAfter int64
	var hasAutoArchiveAfter bool
	autoArchiveAfterVal := data.Value["autoArchiveAfter"]
	if len(autoArchiveAfterVal) > 0 {
		parsed, err := strconv.ParseInt(autoArchiveAfterVal[0], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid autoArchiveAfter value: %w", err)
		}
		if parsed < 0 {
			return nil, errors.New("autoArchiveAfter must be a non-negative number")
		}
		autoArchiveAfter = parsed
		hasAutoArchiveAfter = true
	}

	var autoArchiveDuration string
	autoArchiveDurationVal := data.Value["autoArchiveDuration"]
	if len(autoArchiveDurationVal) > 0 {
		autoArchiveDuration = autoArchiveDurationVal[0]
		// Validate autoArchiveDuration
		validDurations := map[string]bool{
			"days":   true,
			"weeks":  true,
			"months": true,
			"years":  true,
		}
		if !validDurations[autoArchiveDuration] {
			return nil, errors.New("autoArchiveDuration must be one of: days, weeks, months, years")
		}
	}

	// If autoArchiveAfter is 0 and duration is provided, return nil to remove archive date (for updates)
	if hasAutoArchiveAfter && autoArchiveAfter == 0 && autoArchiveDuration != "" {
		return nil, nil
	}

	// Calculate archive date if both values are provided and autoArchiveAfter > 0
	if autoArchiveAfter > 0 && autoArchiveDuration != "" {
		now := time.Now()
		var calculatedDate time.Time

		switch autoArchiveDuration {
		case "days":
			calculatedDate = now.AddDate(0, 0, int(autoArchiveAfter))
		case "weeks":
			calculatedDate = now.AddDate(0, 0, int(autoArchiveAfter)*7)
		case "months":
			calculatedDate = now.AddDate(0, int(autoArchiveAfter), 0)
		case "years":
			calculatedDate = now.AddDate(int(autoArchiveAfter), 0, 0)
		}

		return &calculatedDate, nil
	} else if (autoArchiveAfter > 0 && autoArchiveDuration == "") || (hasAutoArchiveAfter && autoArchiveAfter == 0 && autoArchiveDuration != "") {
		return nil, errors.New("both autoArchiveAfter and autoArchiveDuration must be provided together")
	}

	// Return nil if no archive settings are provided
	return nil, nil
}

func deduplicateStrings(input []string) []string {
	seen := make(map[string]struct{})
	result := make([]string, 0, len(input))
	for _, v := range input {
		if _, ok := seen[v]; !ok {
			seen[v] = struct{}{}
			result = append(result, v)
		}
	}
	return result
}

func validateImageFile(file *multipart.FileHeader) error {
	if file.Size > maxImageFileSize {
		return fmt.Errorf("image size exceeds 5MB limit")
	}
	allowedMimeTypes := map[string]bool{
		"image/png":  true,
		"image/jpeg": true,
		"image/jpg":  true,
	}
	fileContentType := file.Header.Get("Content-Type")
	if !allowedMimeTypes[fileContentType] {
		return fmt.Errorf("invalid image format, only PNG and JPEG are allowed")
	}
	return nil
}

func (s *Service) SearchHives(c *gin.Context, params SearchHivesParams) {
	ctx := c.Request.Context()

	hives, err := s.HiveService.SearchHives(ctx, params.Q, params.Offset, params.Limit)
	if err != nil {
		errMsg := "failed to search hives"
		s.Logger.Error(errMsg, zap.Error(err))
		errorsx.HandleError(c, err)
		return
	}

	ginutil.JSON(c, convertToSearchHivesResp(hives), "Success")
}

func convertToSearchHivesResp(hives []model.Hive) []SearchHivesResponse {
	var resp []SearchHivesResponse
	for _, hive := range hives {
		resp = append(resp, SearchHivesResponse{
			DocumentId: hive.DocumentID,
			Name:       hive.Name,
		})
	}
	return resp
}

func (s *Service) GetHiveHoneycombs(c *gin.Context, params GetHiveHoneycombsParams) {
	ctx := c.Request.Context()

	var req HiveHoneycombsRequest
	err := c.BindJSON(&req)
	if err != nil {
		errMsg := "failed to decode hive honeycombs request"
		s.Logger.Error(errMsg, zap.Error(err))
		ginutil.JSONError(c, http.StatusBadRequest, nil, errMsg+": %v", err)
		return
	}

	honeycombs, err := s.HiveService.GetHiveHoneycombs(ctx, params.HiveID, req.Title, req.Description)
	if err != nil {
		errMsg := "failed to get hive honeycombs"
		s.Logger.Error(errMsg, zap.Error(err))
		errorsx.HandleError(c, err)
		return
	}

	ginutil.JSON(c, convertToHiveHoneycombsResp(honeycombs), "Success")
}

func convertToHiveHoneycombsResp(honeycombs []honeycombModel.Honeycomb) HiveHoneycombsResponse {
	var resp HiveHoneycombsResponse
	for _, h := range honeycombs {
		resp.Honeycombs = append(resp.Honeycombs, h.Name)
	}
	return resp
}
