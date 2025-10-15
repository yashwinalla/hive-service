package store

import (
	"github.com/hivemindd/hive-service/internal/model"
	"github.com/hivemindd/kit/docid"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	entities := []interface{}{
		model.Hive{},
		model.HiveMember{},
		model.Post{},
		model.Draft{},
		model.Like{},
		model.Comment{},
		model.Share{},
		model.Report{},
		model.HiveOptionalRule{},
		model.HiveOptionalRuleSelection{},
		model.HiddenPost{},
		model.SavedPost{},
	}
	for i := range entities {
		err := migrateModel(db, entities[i])
		if err != nil {
			return err
		}
	}
	// Seed default optional rules
	if err := seedOptionalRules(db); err != nil {
		return err
	}
	return nil
}

func migrateModel(db *gorm.DB, dst any) error {
	return db.Migrator().AutoMigrate(dst)
}

// seedOptionalRules inserts predefined optional rules if they do not exist (by name)
func seedOptionalRules(db *gorm.DB) error {
	rules := []model.HiveOptionalRule{
		{DocumentID: docid.New(), Name: "Membership Approval Required", Description: "Members must be approved before joining the Hive/Swarm/Project."},
		{DocumentID: docid.New(), Name: "Post Moderation Before Publishing", Description: "Moderator must manually approve posts before they appear. (Note: AI validation still runs for content compliance behind the scenes.)"},
		{DocumentID: docid.New(), Name: "No Anonymous Posting", Description: "Only verified profiles can post or comment."},
		{DocumentID: docid.New(), Name: "Content Expiry", Description: "Posts auto-archive after X days/weeks."},
		{DocumentID: docid.New(), Name: "Topic Whitelisting", Description: "Posts limited to specific pre-approved skilltags/honeycombs."},
		{DocumentID: docid.New(), Name: "Zero External Links", Description: "External links not allowed — reduces spam risk."},
		{DocumentID: docid.New(), Name: "Minimum Reputation to Post", Description: "Only users with a minimum Honey score or reputation can post."},
		{DocumentID: docid.New(), Name: "Strict Language Filter", Description: "Enhanced filters for profanity/toxicity (in addition to AI checks)."},
		{DocumentID: docid.New(), Name: "Pinned Moderator Announcements", Description: "Moderators can pin important posts to top of timeline."},
		{DocumentID: docid.New(), Name: "Restricted File Uploads", Description: "Limit uploads to images only — block large files or videos."},
		{DocumentID: docid.New(), Name: "Daily Post Limit", Description: "Limit the number of posts a member can make each day."},
		{DocumentID: docid.New(), Name: "Moderator Invitation Only", Description: "Swarms/Projects can only be created by moderators or by invitation."},
		{DocumentID: docid.New(), Name: "Conflict of Interest Declarations", Description: "Members declare affiliations for transparency on certain posts."},
		{DocumentID: docid.New(), Name: "Mentor Mode Enabled", Description: "Group operates as a mentorship space; posts must be helpful and constructive."},
		{DocumentID: docid.New(), Name: "Collaboration Mode Only", Description: "Posts must be actionable — e.g., open tasks, swarms, or project calls."},
		{DocumentID: docid.New(), Name: "Verified Contributors Only", Description: "Only Level 3 (verified) members can contribute content."},
	}

	for _, r := range rules {
		var existing model.HiveOptionalRule
		if err := db.Where("name = ?", r.Name).First(&existing).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				if err := db.Create(&r).Error; err != nil {
					return err
				}
			} else {
				return err
			}
		}
	}
	return nil
}
