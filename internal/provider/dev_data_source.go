package provider

import (
    "context"
    "fmt"

    "github.com/hashicorp/terraform-plugin-framework/datasource"
    "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
    "github.com/hashicorp/terraform-plugin-framework/types"

    "terraform-provider-devops/internal/client"
)

var (
  _ datasource.DataSource = &devDataSource{}
  _ datasource.DataSourceWithConfigure = &devDataSource{}
)

func NewDevDataSource() datasource.DataSource {
    return &devDataSource{}
}

type devDataSource struct{
    client *client.Client
}

type devDataSourceModel struct {
    Name types.String `tfsdk:"name"`
    ID types.String `tfsdk:"id"`
    Engineers []engineersModel `tfsdk:"engineers"`
}

func (d *devDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
    resp.TypeName = req.ProviderTypeName + "_dev"
}

func (d *devDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
    var config devDataSourceModel
    diags := req.Config.Get(ctx, &config)
    resp.Diagnostics.Append(diags...)
    if resp.Diagnostics.HasError() {
        return
    }

    dev, err := d.client.GetDev(config.ID.ValueString())
    if err != nil {
      resp.Diagnostics.AddError(
        "Unable to Read HashiCups Dev",
        err.Error(),
      )
      return
    }

    // Map response body to model
    var state devDataSourceModel
    state.Name = types.StringValue(dev.Name)
    state.ID = types.StringValue(dev.ID)
    
    for _, engineer := range dev.Engineers {
      engineerState := engineersModel{
        Name:        types.StringValue(engineer.Name),
        ID:          types.StringValue(engineer.ID),
        Email:       types.StringValue(engineer.Email),
      }
      state.Engineers = append(state.Engineers, engineerState)
    }


    // Set state
    diags = resp.State.Set(ctx, &state)
    resp.Diagnostics.Append(diags...)
    if resp.Diagnostics.HasError() {
      return
    }
}


// Configure adds the provider configured client to the data source.
func (d *devDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
  // Add a nil check when handling ProviderData because Terraform
  // sets that data after it calls the ConfigureProvider RPC.
  if req.ProviderData == nil {
    return
  }

  client, ok := req.ProviderData.(*client.Client)
  if !ok {
    resp.Diagnostics.AddError(
      "Unexpected Data Source Configure Type",
      fmt.Sprintf("Expected *client.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
    )

    return
  }

  d.client = client
}

// Schema defines the schema for the data source.
func (d *devDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
  resp.Schema = schema.Schema{
    Attributes: map[string]schema.Attribute{
      "name": schema.StringAttribute{
        Computed: true,
      },
      "id": schema.StringAttribute{
        Required: true,
      },
      "engineers": schema.ListNestedAttribute{
        Computed: true,
        NestedObject: schema.NestedAttributeObject{
          Attributes: map[string]schema.Attribute{
            "name": schema.StringAttribute{
              Computed: true,
            },
            "id": schema.StringAttribute{
              Computed: true,
            },
            "email": schema.StringAttribute{
              Computed: true,
            },
          },
        },
      },
    },
  }
}
