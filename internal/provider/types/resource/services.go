package resource

import (
	"context"
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectdefault"

	"terraform-provider-render/internal/provider/common"
	"terraform-provider-render/internal/provider/common/validators"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/resourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var ServiceID = schema.StringAttribute{
	Computed:    true,
	Description: "Unique identifier for the service",
	PlanModifiers: []planmodifier.String{
		stringplanmodifier.UseStateForUnknown(),
	},
}

var Slug = schema.StringAttribute{
	Computed:    true,
	Description: "Unique slug for the service",
	PlanModifiers: []planmodifier.String{
		stringplanmodifier.UseStateForUnknown(),
	},
}

var ServiceName = schema.StringAttribute{
	Required:    true,
	Description: "Name of the service",
	Validators:  []validator.String{validators.StringNotEmpty},
}

var Runtime = schema.StringAttribute{
	Required:            true,
	Description:         "Runtime of the service to use. Must be one of elixir, go, node, python, ruby, rust.",
	MarkdownDescription: "Runtime of the service to use. Must be one of `elixir`, `go`, `node`, `python`, `ruby`, `rust`.",
	Validators: []validator.String{
		stringvalidator.OneOf(
			"elixir",
			"go",
			"node",
			"python",
			"ruby",
			"rust",
		),
	},
}

var CronJobSchedule = schema.StringAttribute{
	Required:    true,
	Description: "Cron schedule to run the job",
	Validators:  []validator.String{validators.StringNotEmpty},
}

var CronJobPlan = schema.StringAttribute{
	Required:            true,
	Description:         "Plan to use for the cron job. Must be one of 0.5c-512mb, 1c-2g, 2c-4g, 2c-8g, 2c-16g, 4c-8g, 4c-16g, 4c-32g, 8c-16g, 8c-32g, 8c-64g, or a custom plan.",
	MarkdownDescription: "Plan to use for the cron job. Must be one of `0.5c-512mb`, `1c-2g`, `2c-4g`, `2c-8g`, `2c-16g`, `4c-8g`, `4c-16g`, `4c-32g`, `8c-16g`, `8c-32g`, `8c-64g`, or a custom plan.",
}

var Plan = schema.StringAttribute{
	Required:            true,
	Description:         "Plan to use for the service. Must be one of starter, standard, pro, pro_plus, pro_max, pro_ultra, or a custom plan.",
	MarkdownDescription: "Plan to use for the service. Must be one of `starter`, `standard`, `pro`, `pro_plus`, `pro_max`, `pro_ultra`, or a custom plan.",
}

var RegionValidator = stringvalidator.OneOf(
	"frankfurt",
	"ohio",
	"oregon",
	"singapore",
	"virginia",
)

var KeyValueConnectionInfo = schema.SingleNestedAttribute{
	Description:         "Key Value connection info.",
	MarkdownDescription: "Key Value connection info.",
	Computed:            true,
	Sensitive:           true,
	PlanModifiers: []planmodifier.Object{
		objectplanmodifier.UseStateForUnknown(),
	},
	Attributes: map[string]schema.Attribute{
		"external_connection_string": schema.StringAttribute{
			Description: "Connection string for external access. Use this to connect to the key value from outside of Render.",
			Computed:    true,
			Sensitive:   true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"internal_connection_string": schema.StringAttribute{
			Description: "Connection string for internal access. Use this to connect to the key value from within the same Render region.",
			Computed:    true,
			Sensitive:   true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"cli_command": schema.StringAttribute{
			Description: "Command to connect to the key value using a command line tool (redis-cli or valkey-cli).",
			Computed:    true,
			Sensitive:   true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
	},
}

var RedisConnectionInfo = schema.SingleNestedAttribute{
	Description:         "Redis connection info.",
	MarkdownDescription: "Redis connection info.",
	Computed:            true,
	Sensitive:           true,
	PlanModifiers: []planmodifier.Object{
		objectplanmodifier.UseStateForUnknown(),
	},
	Attributes: map[string]schema.Attribute{
		"external_connection_string": schema.StringAttribute{
			Description: "Connection string for external access. Use this to connect to the redis from outside of Render.",
			Computed:    true,
			Sensitive:   true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"internal_connection_string": schema.StringAttribute{
			Description: "Connection string for internal access. Use this to connect to the redis from within the same Render region.",
			Computed:    true,
			Sensitive:   true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"redis_cli_command": schema.StringAttribute{
			Description: "Command to connect to the redis using the redis command line tool.",
			Computed:    true,
			Sensitive:   true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
	},
}

var Region = schema.StringAttribute{
	Required:            true,
	Description:         "Region to deploy the service. One of frankfurt, ohio, oregon, singapore, virginia.",
	MarkdownDescription: "[Region](https://render.com/docs/regions) to deploy the service. One of `frankfurt`, `ohio`, `oregon`, `singapore`, `virginia`.",
	Validators: []validator.String{
		RegionValidator,
	},
	PlanModifiers: []planmodifier.String{
		stringplanmodifier.RequiresReplace(),
	},
}

var HealthCheckPath = schema.StringAttribute{
	Optional:            true,
	Computed:            true,
	Description:         "If you're running a server, enter the path where your server will always return a 200 OK response. We use it to monitor your app and for zero downtime deploys.",
	MarkdownDescription: "If you're running a server, enter the path where your server will always return a 200 OK response. We use it to monitor your app and for [zero downtime deploys](https://render.com/docs/deploys#zero-downtime-deploys).",
	Default:             stringdefault.StaticString(""),
}

var NumInstances = schema.Int64Attribute{
	Optional:    true,
	Computed:    true,
	Description: "Number of replicas of the service to run. Defaults to 1 on service creation and current instance count on update. To hand instance count back to Render (for example, when enabling autoscaling), remove num_instances from your config and run `terraform state rm` for this attribute — simply unsetting num_instances will preserve the last-known value in state.",
	Validators: []validator.Int64{
		int64validator.Between(1, 100),
	},
	PlanModifiers: []planmodifier.Int64{
		int64planmodifier.UseStateForUnknown(),
	},
}

var PRPreviewsEnabled = schema.BoolAttribute{
	Optional:            true,
	Computed:            true,
	Description:         "Enable pull request previews for the service.",
	DeprecationMessage:  "Configure previews.generation instead",
	MarkdownDescription: "Enable [pull request previews](https://render.com/docs/pull-request-previews#pull-request-previews-git-backed) for the service.",
}

var PublishPath = schema.StringAttribute{
	Optional:    true,
	Computed:    true,
	Default:     stringdefault.StaticString("public"),
	Description: "Path to the directory that contains the build artifacts to publish for a static site. Defaults to public/.",
}

type autoDeployTriggerDefaultModifier struct{}

func (m autoDeployTriggerDefaultModifier) Description(_ context.Context) string {
	return "Sets the Automatic deploy behavior for a Git-based service."
}

func (m autoDeployTriggerDefaultModifier) MarkdownDescription(_ context.Context) string {
	return "Sets the Automatic deploy behavior for a Git-based service."
}

func (m autoDeployTriggerDefaultModifier) PlanModifyString(
	ctx context.Context,
	req planmodifier.StringRequest,
	resp *planmodifier.StringResponse,
) {
	if !req.ConfigValue.IsUnknown() && !req.ConfigValue.IsNull() {
		return
	}

	var autoDeploy types.Bool
	siblingPath := req.Path.ParentPath().AtName("auto_deploy")
	req.Config.GetAttribute(ctx, siblingPath, &autoDeploy)
	if autoDeploy.IsNull() || autoDeploy.IsUnknown() {
		resp.PlanValue = types.StringValue("commit")
	}
}

var AutoDeployTrigger = schema.StringAttribute{
	Optional:            true,
	Computed:            true,
	Description:         "Sets the Automatic deploy behavior for a Git-based service. Must be one of commit, checksPass, or off. Defaults to commit.",
	MarkdownDescription: "Sets the [Automatic deploy](https://render.com/docs/deploys#configuring-auto-deploys) behavior for a Git-based service. Must be one of `commit`, `checksPass`, or `off`. Defaults to `commit`.",
	Validators: []validator.String{
		stringvalidator.OneOf(
			"off",
			"commit",
			"checksPass",
		),
	},
	PlanModifiers: []planmodifier.String{
		autoDeployTriggerDefaultModifier{},
	},
}

type autoDeployModifier struct{}

func (m autoDeployModifier) PlanModifyBool(
	ctx context.Context,
	req planmodifier.BoolRequest,
	resp *planmodifier.BoolResponse,
) {
	if !req.ConfigValue.IsUnknown() && !req.ConfigValue.IsNull() {
		return
	}

	var autoDeployTrigger types.String
	siblingPath := req.Path.ParentPath().AtName("auto_deploy_trigger")
	req.Config.GetAttribute(ctx, siblingPath, &autoDeployTrigger)
	if autoDeployTrigger.IsNull() || autoDeployTrigger.IsUnknown() {
		resp.PlanValue = types.BoolValue(true)
	}
}

func (m autoDeployModifier) Description(_ context.Context) string {
	return "Automatic deploy on every push to your repository, or changes to your service settings or environment."
}

func (m autoDeployModifier) MarkdownDescription(_ context.Context) string {
	return "[Automatic deploy](https://render.com/docs/deploys#automatic-git-deploys) on every push to your repository, or changes to your service settings or environment."
}

var AutoDeploy = schema.BoolAttribute{
	Computed: true,
	Optional: true,
	PlanModifiers: []planmodifier.Bool{
		autoDeployModifier{},
	},
	Description:         "Automatic deploy on every push to your repository, or changes to your service settings or environment.",
	DeprecationMessage:  "Configure auto_deploy_trigger instead",
	MarkdownDescription: "[Automatic deploy](https://render.com/docs/deploys#automatic-deploys) on every push to your repository, or changes to your service settings or environment.",
}

var BuildCommand = schema.StringAttribute{
	Required:    true,
	Description: "Command to build the service",
}

var StartCommand = schema.StringAttribute{
	Optional:            true,
	Description:         "Command to run the service. When using native runtimes, this will be used as the start command. For Docker and image-backed services, this will override the default Docker command for the image.",
	MarkdownDescription: "Command to run the service. When using native runtimes, this will be used as the start command and is required. For [Docker](https://render.com/docs/docker) and [image-backed](https://render.com/docs/deploy-an-image) services, this will override the default Docker command for the image.",
}

var MaintenanceMode = schema.SingleNestedAttribute{
	Optional:    true,
	Computed:    true,
	Description: "Maintenance mode settings for the service.",
	Default:     objectdefault.StaticValue(common.DefaultMaintenanceMode()),
	Attributes: map[string]schema.Attribute{
		"enabled": schema.BoolAttribute{
			Optional:    true,
			Computed:    true,
			Default:     booldefault.StaticBool(false),
			Description: "Whether maintenance mode is enabled",
		},
		"uri": schema.StringAttribute{
			Optional:    true,
			Computed:    true,
			Default:     stringdefault.StaticString(""),
			Description: "URI to redirect to when maintenance mode is enabled",
		},
	},
}

var MaxShutdownDelaySeconds = schema.Int64Attribute{
	Optional:    true,
	Computed:    true,
	Description: "The maximum amount of time (in seconds) that Render waits for your application process to exit gracefully after sending it a SIGTERM signal before sending a SIGKILL signal.",
	Validators: []validator.Int64{
		int64validator.Between(1, 300),
	},
}

var Branch = schema.StringAttribute{
	Required:    true,
	Description: "Branch of the git repository to build.",
}

var RepoURL = schema.StringAttribute{
	Required:    true,
	Description: "URL of the git repository to build.",
	Validators:  []validator.String{validators.StringNotEmpty},
}

var RootDirectory = schema.StringAttribute{
	Computed:            true,
	Optional:            true,
	Description:         "When you specify a root directory, Render runs all your commands in the specified directory and ignores changes outside the directory. Defaults to the repository root.",
	MarkdownDescription: "When you specify a [root directory](https://render.com/docs/monorepo-support#root-directory), Render runs all your commands in the specified directory and ignores changes outside the directory. Defaults to the repository root.",
}

var Routes = schema.ListNestedAttribute{
	Optional:            true,
	Description:         "List of redirect and rewrite rules to apply to a static site.",
	MarkdownDescription: "List of [redirect and rewrite rules](https://render.com/docs/redirects-rewrites) to apply to a static site.",
	NestedObject: schema.NestedAttributeObject{
		Attributes: map[string]schema.Attribute{
			"source": schema.StringAttribute{
				Required:    true,
				Description: "Source path to match.",
			},
			"destination": schema.StringAttribute{
				Required:    true,
				Description: "Destination path to route to.",
			},
			"type": schema.StringAttribute{
				Required:    true,
				Description: "Type of route. Either redirect or rewrite.",
				Validators: []validator.String{
					stringvalidator.OneOf(
						"redirect",
						"rewrite",
					),
				},
			},
		},
	},
}

var ServiceURL = schema.StringAttribute{
	Computed:    true,
	Description: "URL that the service is accessible from.",
	PlanModifiers: []planmodifier.String{
		stringplanmodifier.UseStateForUnknown(),
	},
}

var Disk = schema.SingleNestedAttribute{
	Description:         "Persistent disk to attach to the service.",
	MarkdownDescription: "[Persistent disk](https://render.com/docs/disks) to attach to the service.",
	Optional:            true,
	Attributes: map[string]schema.Attribute{
		"id": schema.StringAttribute{
			Computed:    true,
			Description: "Unique identifier for the disk",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"name": schema.StringAttribute{
			Required:    true,
			Description: "Name of the disk",
		},
		"size_gb": schema.Int64Attribute{
			Required:    true,
			Description: "Size of the disk in GB",
			Validators: []validator.Int64{
				int64validator.Between(1, 1000),
			},
		},
		"mount_path": schema.StringAttribute{
			Required:    true,
			Description: "Absolute path to mount the disk.",
			Validators: []validator.String{
				stringvalidator.RegexMatches(regexp.MustCompile(`^/.+`), "mount_path must be an absolute path starting with /"),
			},
		},
	},
}

type BuildFilterModel struct {
	IgnoredPaths []types.String `tfsdk:"ignored_paths"`
	Paths        []types.String `tfsdk:"paths"`
}

var BuildFilter = schema.SingleNestedAttribute{
	Optional:            true,
	Description:         "Apply build filters to configure which changes in your git repository trigger automatic deploys. If you've defined a root directory, you can still define paths outside of the root directory.",
	MarkdownDescription: "Apply [build filters](https://render.com/docs/monorepo-support#build-filters) to configure which changes in your git repository trigger automatic deploys. If you've defined a root directory, you can still define paths outside of the root directory.",
	Attributes: map[string]schema.Attribute{
		"paths": schema.ListAttribute{
			ElementType: types.StringType,
			Optional:    true,
			Description: "Changes that match these paths will trigger a new build.",
		},
		"ignored_paths": schema.ListAttribute{
			ElementType: types.StringType,
			Optional:    true,
			Description: "Changes that match these paths will not trigger a new build.",
		},
	},
	Validators: []validator.Object{
		validators.NestedAttributeSet(
			path.MatchRelative().AtName("paths"),
			path.MatchRelative().AtName("ignored_paths"),
		),
	},
}

var Previews = schema.SingleNestedAttribute{
	Optional:            true,
	Computed:            true,
	Description:         "Pull request previews settings",
	MarkdownDescription: "[Pull request previews](https://render.com/docs/pull-request-previews#pull-request-previews-git-backed) settings",
	PlanModifiers: []planmodifier.Object{
		objectplanmodifier.UseStateForUnknown(),
	},
	Attributes: map[string]schema.Attribute{
		"generation": schema.StringAttribute{
			Optional:            true,
			Computed:            true,
			Description:         "Generation mode for pull request previews. One of `off`, `manual`, or `automatic`. Defaults to `off`.",
			MarkdownDescription: "Generation mode for [pull request previews](https://render.com/docs/pull-request-previews#pull-request-previews-git-backed). One of `off`, `manual`, or `automatic`. Defaults to `off`.",
			Validators:          []validator.String{stringvalidator.OneOf("off", "manual", "automatic")},
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
	},
}

var PreviewGenerationValidator = resourcevalidator.Conflicting(
	path.MatchRoot("pull_request_previews_enabled"),
	path.MatchRoot("previews").AtName("generation"),
)
