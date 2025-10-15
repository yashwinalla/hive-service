package config

type Config struct {
	DatabaseURI           string   `envconfig:"DATABASE_URI" required:"true"`
	ExpertServiceGRPCAddr string   `envconfig:"EXPERT_SERVICE_GRPC_ADDR" required:"true"`
	Firebase              Firebase `envconfig:"FIREBASE" required:"true"`
	GCSBucketName         string   `envconfig:"GCS_BUCKET_NAME" required:"true"`
	GRPCServerHost        string   `envconfig:"GRPC_SERVER_HOST" required:"true"`
	GRPCServerPort        string   `envconfig:"HIVE_GRPC_SERVER_PORT" required:"true"`
	HiveminddLogoURL      string   `envconfig:"HIVEMINDD_LOGO_URL" required:"true"`
	LlmLiteModel          string   `envconfig:"HIVE_LLM_LITE_MODEL" required:"true"`
	OTLPEndpoint          string   `envconfig:"OTLP_TRACES_ENDPOINT" required:"false"`
	OpenRouterAPIKey      string   `envconfig:"HIVE_OPEN_ROUTER_API_KEY" required:"true"`
	OpenRouterURL         string   `envconfig:"HIVE_OPEN_ROUTER_URL" required:"true"`
	ProjectID             string   `envconfig:"PROJECT_ID" required:"true"`
	Rabbit                Rabbit   `envconfig:"RABBIT" required:"true"`
	SentryDSN             string   `envconfig:"SENTRY_DSN" required:"true"`
	ServerPort            string   `envconfig:"HIVE_SERVICE_SERVER_PORT" required:"true"`
	WebAppURL             string   `envconfig:"WEB_APP_URL" required:"true"`
}

type Firebase struct {
	PrivateKey string `envconfig:"PRIVATE_KEY" required:"true"`
	ProjectID  string `envconfig:"PROJECT_ID" required:"true"`
}

type Rabbit struct {
	URI                              string `envconfig:"URI" required:"true"`
	POST_PROFILE_EVENTS_FANOUT       string `envconfig:"POST_PROFILE_EVENTS_FANOUT" required:"true"`
	POST_INTERACTION_EVENTS_EXCHANGE string `envconfig:"POST_INTERACTION_EVENTS_EXCHANGE" required:"true"`
	LIKE_INTERACTION_ROUTING_KEY     string `envconfig:"LIKE_INTERACTION_ROUTING_KEY" required:"true"`
	COMMENT_INTERACTION_ROUTING_KEY  string `envconfig:"COMMENT_INTERACTION_ROUTING_KEY" required:"true"`
	SHARE_INTERACTION_ROUTING_KEY    string `envconfig:"SHARE_INTERACTION_ROUTING_KEY" required:"true"`
	HIVE_EVENTS_QUEUE                string `envconfig:"HIVE_EVENTS_QUEUE" required:"true"`
	HONEYCOMB_EVENTS_QUEUE           string `envconfig:"HONEYCOMB_EVENTS_QUEUE" required:"true"`
}
