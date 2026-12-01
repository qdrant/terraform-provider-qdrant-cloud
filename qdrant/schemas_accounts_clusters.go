package qdrant

import (
	"fmt"
	"sort"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"

	qcCluster "github.com/qdrant/qdrant-cloud-public-api/gen/go/qdrant/cloud/cluster/v1"
	commonv1 "github.com/qdrant/qdrant-cloud-public-api/gen/go/qdrant/cloud/common/v1"
)

const (
	hybridCloudClusterID = "hybrid"

	clustersFieldTemplate      = "Clusters Schema %s field"
	clustersAccountIDFieldName = "account_id"
	clustersClustersFieldName  = "clusters"

	clusterFieldTemplate                               = "Cluster Schema %s field"
	clusterIdentifierFieldName                         = "id"
	clusterCreatedAtFieldName                          = "created_at"
	clusterAccountIDFieldName                          = "account_id"
	clusterNameFieldName                               = "name"
	clusterLabelsFieldName                             = "labels"
	clusterCloudProviderFieldName                      = "cloud_provider"
	clusterCloudRegionFieldName                        = "cloud_region"
	clusterVersionFieldName                            = "version"
	clusterLastModifiedAtFieldName                     = "last_modified_at"
	clusterPrivateRegionIDFieldName                    = "private_region_id"
	clusterMarkedForDeletionAtFieldName                = "marked_for_deletion_at"
	clusterURLFieldName                                = "url"
	clusterStatusFieldName                             = "status"
	clusterStatusVersionFieldName                      = "version"
	clusterDeleteBackupsOnDestroyFieldName             = "delete_backups_on_destroy"
	clusterStatusNodesUpFieldName                      = "nodes_up"
	clusterStatusRestartedAtFieldName                  = "restarted_at"
	clusterStatusPhaseFieldName                        = "phase"
	clusterStatusReasonFieldName                       = "reason"
	clusterStatusResourcesFieldName                    = "resources"
	clusterStatusScalabilityInfoFieldName              = "scalability_info"
	clusterStatusCapabilitiesFieldName                 = "capabilities"
	clusterCapabilitiesDiskExpansionFieldName          = "disk_expansion"
	clusterCapabilitiesBackupFieldName                 = "backup"
	clusterCapabilityStatusFieldName                   = "status"
	clusterCapabilityReasonFieldName                   = "reason"
	clusterNodeResourcesSummaryDiskFieldName           = "disk"
	clusterNodeResourcesSummaryRamFieldName            = "ram"
	clusterNodeResourcesSummaryCpuFieldName            = "cpu"
	clusterNodeResourcesBaseFieldName                  = "base"
	clusterNodeResourcesComplimentaryFieldName         = "complimentary"
	clusterNodeResourcesAdditionalFieldName            = "additional"
	clusterNodeResourcesReservedFieldName              = "reserved"
	clusterNodeResourcesAvailableFieldName             = "available"
	clusterScalabilityInfoStatusFieldName              = "status"
	clusterScalabilityInfoReasonFieldName              = "reason"
	configurationFieldName                             = "configuration"
	nodeConfigurationFieldName                         = "node_configuration"
	numberOfNodesFieldName                             = "number_of_nodes"
	packageIDFieldName                                 = "package_id"
	resourceConfigurationsFieldName                    = "resource_configurations"
	resourceConfigurationAmountFieldName               = "amount"
	resourceConfigurationResourceTypeFieldName         = "resource_type"
	resourceConfigurationResourceUnitFieldName         = "resource_unit"
	nodeSelectorFieldName                              = "node_selector"
	tolerationsFieldName                               = "tolerations"
	tolerationKeyFieldName                             = "key"
	tolerationOperatorFieldName                        = "operator"
	tolerationValueFieldName                           = "value"
	tolerationEffectFieldName                          = "effect"
	tolerationSecondsFieldName                         = "toleration_seconds"
	topologySpreadConstraintsFieldName                 = "topology_spread_constraints"
	topologySpreadConstraintMaxSkewFieldName           = "max_skew"
	topologySpreadConstraintTopologyKeyFieldName       = "topology_key"
	topologySpreadConstraintWhenUnsatisfiableFieldName = "when_unsatisfiable"
	annotationsFieldName                               = "annotations"
	allowedIpSourceRangesFieldName                     = "allowed_ip_source_ranges"
	serviceTypeFieldName                               = "service_type"
	serviceAnnotationsFieldName                        = "service_annotations"
	podLabelsFieldName                                 = "pod_labels"
	clusterStorageConfigurationFieldName               = "cluster_storage_configuration"
	clusterStorageTierTypeFieldName                    = "storage_tier_type"
	clusterDatabaseStorageClassFieldName               = "database_storage_class"
	clusterSnapshotStorageClassFieldName               = "snapshot_storage_class"
	clusterVolumeSnapshotClassFieldName                = "volume_snapshot_class"
	databaseConfigurationFieldName                     = "database_configuration"
	dbConfigCollectionFieldName                        = "collection"
	dbConfigStorageFieldName                           = "storage"
	dbConfigServiceFieldName                           = "service"
	dbConfigLogLevelFieldName                          = "log_level"
	dbConfigTlsFieldName                               = "tls"
	dbConfigInferenceFieldName                         = "inference"
	dbConfigReservedCpuPercentageFieldName             = "reserved_cpu_percentage"
	dbConfigReservedMemoryPercentageFieldName          = "reserved_memory_percentage"
	dbConfigGpuTypeFieldName                           = "gpu_type"
	dbConfigRestartPolicyFieldName                     = "restart_policy"
	dbConfigRebalanceStrategyFieldName                 = "rebalance_strategy"
	dbConfigCollectionReplicationFactor                = "replication_factor"
	dbConfigCollectionWriteConsistencyFactor           = "write_consistency_factor"
	dbConfigCollectionVectorsFieldName                 = "vectors"
	dbConfigCollectionVectorsOnDiskFieldName           = "on_disk"
	dbConfigStoragePerformanceFieldName                = "performance"
	dbConfigStoragePerfOptimizerCpuBudget              = "optimizer_cpu_budget"
	dbConfigStoragePerfAsyncScorer                     = "async_scorer"
	dbConfigServiceApiKeyFieldName                     = "api_key"
	dbConfigServiceReadOnlyApiKeyFieldName             = "read_only_api_key"
	dbConfigServiceJwtRbacFieldName                    = "jwt_rbac"
	dbConfigServiceForceIncludeJwtRbacFieldName        = "force_include_jwt_rbac"
	dbConfigServiceEnableTlsFieldName                  = "enable_tls"
	dbConfigSecretKeyRefSecretNameFieldName            = "secret_name"
	dbConfigSecretKeyRefSecretKeyFieldName             = "secret_key"
	dbConfigTlsCertFieldName                           = "cert"
	dbConfigTlsKeyFieldName                            = "key"
	dbConfigInferenceEnabledFieldName                  = "enabled"
	dbConfigAuditLoggingFieldName                      = "audit_logging"
	dbConfigAuditLoggingEnabledFieldName               = "enabled"
	dbConfigAuditLoggingRotationFieldName              = "rotation"
	dbConfigAuditLoggingMaxLogFilesFieldName           = "max_log_files"
	dbConfigAuditLoggingTrustForwardedHeadersFieldName = "trust_forwarded_headers"
	dbConfigAuditLoggingOutputFieldName                = "output"

	// Backward compatibility.
	fieldAmount       = "amount"
	fieldResourceType = "resource_type"
	fieldResourceUnit = "resource_unit"

	descriptionAmount       = "The amount of the resource"
	descriptionResourceType = "The type of the resource"
	descriptionResourceUnit = "The unit of the resource"
)

// accountsClustersSchema defines the schema for a cluster list data-source.
func accountsClustersSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		clustersAccountIDFieldName: {
			Description: fmt.Sprintf(clustersFieldTemplate, "Identifier of the account"),
			Type:        schema.TypeString,
			Computed:    true,
			Optional:    true,
		},
		clustersClustersFieldName: {
			Description: fmt.Sprintf(clustersFieldTemplate, "List of clusters"),
			Type:        schema.TypeList,
			Computed:    true,
			Elem: &schema.Resource{
				Description: fmt.Sprintf(clustersFieldTemplate, "Individual cluster"),
				Schema:      accountsClusterSchema(true),
			},
		},
	}
}

// accountsClusterSchema defines the schema for a cluster resource or data-source.
func accountsClusterSchema(asDataSource bool) map[string]*schema.Schema {
	maxItems := 1
	if asDataSource {
		// We should not set Max Items
		maxItems = 0
	}
	return map[string]*schema.Schema{
		clusterIdentifierFieldName: {
			Description: fmt.Sprintf(clusterFieldTemplate, "Identifier of the cluster"),
			Type:        schema.TypeString,
			Required:    asDataSource,
			Computed:    !asDataSource,
		},
		clusterCreatedAtFieldName: {
			Description: fmt.Sprintf(clusterFieldTemplate, "Timestamp when the cluster is created"),
			Type:        schema.TypeString,
			Computed:    true,
		},
		clusterAccountIDFieldName: {
			Description: fmt.Sprintf(clusterFieldTemplate, "Identifier of the account"),
			Type:        schema.TypeString,
			Optional:    true,
			Computed:    true,
		},
		clusterNameFieldName: {
			Description: fmt.Sprintf(clusterFieldTemplate, "Name of the cluster"),
			Type:        schema.TypeString,
			Required:    !asDataSource,
			Computed:    asDataSource,
		},
		clusterLabelsFieldName: {
			Description: fmt.Sprintf(clusterFieldTemplate, "List of labels associated with the cluster"),
			Type:        schema.TypeSet,
			Optional:    !asDataSource,
			Computed:    asDataSource,
			Elem: &schema.Resource{
				Schema: keyValSchema(asDataSource),
			},
			Set: keyValHashFunc,
		},
		clusterCloudProviderFieldName: {
			Description: fmt.Sprintf(clusterFieldTemplate, `Cloud provider where the cluster is hosted.
Must match one of the provider IDs returned by the "qdrant.cloud.platform.v1.PlatformService.ListCloudProviders" method.
For Hybrid cloud this should be "hybrid".`),
			Type:     schema.TypeString,
			Required: !asDataSource,
			ForceNew: !asDataSource, // Cross provider migration isn't supported
			Computed: asDataSource,
		},
		clusterCloudRegionFieldName: {
			Description: fmt.Sprintf(clusterFieldTemplate, `Cloud provider region where the cluster is hosted.
Must match one of the region IDs returned by the "qdrant.cloud.platform.v1.PlatformService.ListCloudProviderRegions" method.
For hybrid this should be the hybrid cloud environment ID.`),
			Type:     schema.TypeString,
			Required: !asDataSource,
			ForceNew: !asDataSource, // Cross region migration isn't supported
			Computed: asDataSource,
		},
		clusterPrivateRegionIDFieldName: {
			Description: fmt.Sprintf(clusterFieldTemplate, "Identifier of the Hybrid cloud region"),
			Type:        schema.TypeString,
			// Computed: deprecated field, back-filled from cloud_region for hybrid
			// clusters in flattenCluster; without it an unset config perpetually diffs (CP-552).
			Computed:   true,
			Optional:   !asDataSource,
			Deprecated: `Please use cloud_provider="hybrid" and the cloud_region field instead`,
		},
		clusterMarkedForDeletionAtFieldName: {
			Description: fmt.Sprintf(clusterFieldTemplate, "Timestamp when this cluster was marked for deletion"),
			Type:        schema.TypeString,
			Computed:    true,
		},
		clusterURLFieldName: {
			Description: fmt.Sprintf(clusterFieldTemplate, "The URL of the endpoint of the Qdrant cluster"),
			Type:        schema.TypeString,
			Computed:    true,
		},
		configurationFieldName: {
			Description: fmt.Sprintf(clusterFieldTemplate, "The configuration options of a cluster"),
			Type:        schema.TypeList, // There is a single required item only, no need for a set.
			Required:    !asDataSource,
			Computed:    asDataSource,
			MaxItems:    maxItems,
			Elem: &schema.Resource{
				Schema: accountsClusterConfigurationSchema(asDataSource),
			},
		},
		clusterStatusFieldName: {
			Description: fmt.Sprintf(clusterFieldTemplate, "The status of the cluster"),
			Type:        schema.TypeList,
			Computed:    true,
			Elem: &schema.Resource{
				Schema: accountsClusterStatusSchema(),
			},
		},
		clusterDeleteBackupsOnDestroyFieldName: {
			Description: "Whether to delete backups when the cluster is destroyed.",
			Type:        schema.TypeBool,
			Optional:    true,
			Default:     true,
		},
	}
}

// accountsClusterConfigurationSchema defines the schema for a cluster configuration resource or data-source.
func accountsClusterConfigurationSchema(asDataSource bool) map[string]*schema.Schema {
	validServiceTypes := protoEnumNames(qcCluster.ClusterServiceType_name)
	validGpuTypes := protoEnumNames(qcCluster.ClusterConfigurationGpuType_name)
	validRestartPolicies := protoEnumNames(qcCluster.ClusterConfigurationRestartPolicy_name)
	validRebalanceStrategies := protoEnumNames(qcCluster.ClusterConfigurationRebalanceStrategy_name)
	serviceType := &schema.Schema{
		Description: fmt.Sprintf("The type of service to use for this cluster in a hybrid cloud environment. Must be one of: %s.", strings.Join(validServiceTypes, ", ")),
		Type:        schema.TypeString,
		Optional:    !asDataSource,
		Computed:    true,
	}
	gpuType := &schema.Schema{
		Description: fmt.Sprintf("The GPU type that should be used for the database. Must be one of: %s.", strings.Join(validGpuTypes, ", ")),
		Type:        schema.TypeString,
		Optional:    !asDataSource,
		Computed:    true,
	}
	restartPolicy := &schema.Schema{
		Description: fmt.Sprintf("The restart policy for the database. Must be one of: %s.", strings.Join(validRestartPolicies, ", ")),
		Type:        schema.TypeString,
		Optional:    !asDataSource,
		Computed:    true,
	}
	rebalanceStrategy := &schema.Schema{
		Description: fmt.Sprintf("The automatic shard rebalancing strategy for the database. Must be one of: %s.", strings.Join(validRebalanceStrategies, ", ")),
		Type:        schema.TypeString,
		Optional:    !asDataSource,
		Computed:    true,
	}
	if !asDataSource {
		serviceType.ValidateDiagFunc = validation.ToDiagFunc(validation.StringInSlice(validServiceTypes, false))
		gpuType.ValidateDiagFunc = validation.ToDiagFunc(validation.StringInSlice(validGpuTypes, false))
		restartPolicy.ValidateDiagFunc = validation.ToDiagFunc(validation.StringInSlice(validRestartPolicies, false))
		rebalanceStrategy.ValidateDiagFunc = validation.ToDiagFunc(validation.StringInSlice(validRebalanceStrategies, false))
	}

	maxItems := 1
	if asDataSource {
		// We should not set Max Items
		maxItems = 0
	}
	return map[string]*schema.Schema{
		clusterVersionFieldName: {
			Description: fmt.Sprintf(clusterFieldTemplate, "Version of the Qdrant cluster"),
			Type:        schema.TypeString,
			Computed:    true,
			Optional:    !asDataSource,
		},
		clusterLastModifiedAtFieldName: {
			Description: fmt.Sprintf(clusterFieldTemplate, "Timestamp when the cluster configuration was last updated"),
			Type:        schema.TypeString,
			Computed:    true,
		},
		numberOfNodesFieldName: {
			Description: fmt.Sprintf(clusterFieldTemplate, "The number of nodes in the cluster"),
			Type:        schema.TypeInt,
			Required:    !asDataSource,
			Computed:    asDataSource,
		},
		nodeConfigurationFieldName: {
			Description: fmt.Sprintf(clusterFieldTemplate, "The node configuration options of a cluster"),
			Type:        schema.TypeList,
			Required:    !asDataSource,
			Computed:    asDataSource,
			MaxItems:    maxItems,
			Elem: &schema.Resource{
				Schema: accountsClusterNodeConfigurationSchema(asDataSource),
			},
		},
		nodeSelectorFieldName: {
			Description: "The node selector for this cluster in a hybrid cloud environment.",
			Type:        schema.TypeSet,
			Optional:    !asDataSource,
			Computed:    true,
			Elem: &schema.Resource{
				Schema: keyValSchema(asDataSource),
			},
			Set: keyValHashFunc,
		},
		tolerationsFieldName: {
			Description: "List of tolerations for this cluster in a hybrid cloud environment.",
			Type:        schema.TypeSet,
			Optional:    !asDataSource,
			Computed:    true,
			Elem: &schema.Resource{
				Schema: tolerationSchema(asDataSource),
			},
			Set: tolerationHashFunc,
		},
		topologySpreadConstraintsFieldName: {
			Description: "List of topology spread constraints for this cluster in a hybrid cloud environment.",
			Type:        schema.TypeSet,
			Optional:    !asDataSource,
			Computed:    true,
			Elem: &schema.Resource{
				Schema: topologySpreadConstraintSchema(asDataSource),
			},
			Set: topologySpreadConstraintHashFunc,
		},
		annotationsFieldName: {
			Description: "List of annotations for this cluster in a hybrid cloud environment.",
			Type:        schema.TypeSet,
			Optional:    !asDataSource,
			Computed:    true,
			Elem: &schema.Resource{
				Schema: keyValSchema(asDataSource),
			},
			Set: keyValHashFunc,
		},
		allowedIpSourceRangesFieldName: {
			Description: "List of allowed IP source ranges for this cluster. On Hybrid Cloud, this will configure the loadBalancerSourceRanges of a LoadBalancer Service.",
			Type:        schema.TypeSet,
			Optional:    !asDataSource,
			Computed:    true,
			Elem: &schema.Schema{
				Type: schema.TypeString,
			},
			Set: schema.HashString,
		},
		serviceTypeFieldName: serviceType,
		serviceAnnotationsFieldName: {
			Description: "List of annotations applied to the service of this cluster in a hybrid cloud environment.",
			Type:        schema.TypeSet,
			Optional:    !asDataSource,
			Computed:    true,
			Elem: &schema.Resource{
				Schema: keyValSchema(asDataSource),
			},
			Set: keyValHashFunc,
		},
		podLabelsFieldName: {
			Description: "List of labels applied to the pods of this cluster in a hybrid cloud environment.",
			Type:        schema.TypeSet,
			Optional:    !asDataSource,
			Computed:    true,
			Elem: &schema.Resource{
				Schema: keyValSchema(asDataSource),
			},
			Set: keyValHashFunc,
		},
		databaseConfigurationFieldName: {
			Description: "Configuration for the Qdrant database engine, primarily for hybrid cloud setups.",
			Type:        schema.TypeList,
			Optional:    !asDataSource,
			Computed:    true,
			MaxItems:    maxItems,
			Elem: &schema.Resource{
				Schema: databaseConfigurationSchema(asDataSource),
			},
		},
		dbConfigReservedCpuPercentageFieldName: {
			Description: "The percentage of CPU resources reserved for system components.",
			Type:        schema.TypeInt,
			Optional:    !asDataSource,
			Computed:    true,
		},
		dbConfigReservedMemoryPercentageFieldName: {
			Description: "The percentage of RAM resources reserved for system components.",
			Type:        schema.TypeInt,
			Optional:    !asDataSource,
			Computed:    true,
		},
		dbConfigGpuTypeFieldName:           gpuType,
		dbConfigRestartPolicyFieldName:     restartPolicy,
		dbConfigRebalanceStrategyFieldName: rebalanceStrategy,
		clusterStorageConfigurationFieldName: {
			Description: "Configuration for cluster storage settings.",
			Type:        schema.TypeList,
			Optional:    !asDataSource,
			Computed:    true,
			MaxItems:    maxItems,
			Elem: &schema.Resource{
				Schema: clusterStorageConfigurationSchema(asDataSource),
			},
		},
	}
}

// accountsClusterNodeConfigurationSchema defines the schema for a cluster node configuration resource or data-source.
func accountsClusterNodeConfigurationSchema(asDataSource bool) map[string]*schema.Schema {
	return map[string]*schema.Schema{
		packageIDFieldName: {
			Description: fmt.Sprintf(clusterFieldTemplate, "The package identifier (specifying: CPU, Memory, and disk size)"),
			Type:        schema.TypeString,
			Required:    !asDataSource,
			Computed:    asDataSource,
		},
		resourceConfigurationsFieldName: {
			Description: descriptionResourceConfiguration,
			Type:        schema.TypeList,
			Optional:    true,
			Elem: &schema.Resource{
				Schema: resourceConfigurationsSchema(asDataSource),
			},
		},
	}
}

// resourceConfigurationsSchema defines the schema structure for resource configurations.
// This is for backwards compatibility.
func resourceConfigurationsSchema(asDataSource bool) map[string]*schema.Schema {
	return map[string]*schema.Schema{
		fieldAmount: {
			Description: descriptionAmount,
			Type:        schema.TypeInt,
			Required:    !asDataSource,
			Computed:    asDataSource,
		},
		fieldResourceType: {
			Description: descriptionResourceType,
			Type:        schema.TypeString,
			Required:    !asDataSource,
			Computed:    asDataSource,
		},
		fieldResourceUnit: {
			Description: descriptionResourceUnit,
			Type:        schema.TypeString,
			Required:    !asDataSource,
			Computed:    asDataSource,
		},
	}
}

// databaseConfigurationSchema defines the schema for the database configuration.
func databaseConfigurationSchema(asDataSource bool) map[string]*schema.Schema {
	validLogLevels := protoEnumNames(qcCluster.DatabaseConfigurationLogLevel_name)
	logLevel := &schema.Schema{
		Description: fmt.Sprintf("Logging level for the database. Must be one of: %s.", strings.Join(validLogLevels, ", ")),
		Type:        schema.TypeString,
		Optional:    !asDataSource,
		Computed:    true,
	}
	if !asDataSource {
		logLevel.ValidateDiagFunc = validation.ToDiagFunc(validation.StringInSlice(validLogLevels, false))
	}

	maxItems := 1
	if asDataSource {
		maxItems = 0
	}
	return map[string]*schema.Schema{
		dbConfigCollectionFieldName: {
			Description: "Default collection parameters.",
			Type:        schema.TypeList,
			Optional:    !asDataSource,
			Computed:    true,
			MaxItems:    maxItems,
			Elem: &schema.Resource{
				Schema: databaseConfigurationCollectionSchema(asDataSource),
			},
		},
		dbConfigStorageFieldName: {
			Description: "Storage-related configuration.",
			Type:        schema.TypeList,
			Optional:    !asDataSource,
			Computed:    true,
			MaxItems:    maxItems,
			Elem: &schema.Resource{
				Schema: databaseConfigurationStorageSchema(asDataSource),
			},
		},
		dbConfigServiceFieldName: {
			Description: "Service-related configuration.",
			Type:        schema.TypeList,
			Optional:    !asDataSource,
			Computed:    true,
			MaxItems:    maxItems,
			Elem: &schema.Resource{
				Schema: databaseConfigurationServiceSchema(asDataSource),
			},
		},
		dbConfigLogLevelFieldName: logLevel,
		dbConfigTlsFieldName: {
			Description: "TLS configuration for the database.",
			Type:        schema.TypeList,
			Optional:    !asDataSource,
			Computed:    true,
			MaxItems:    maxItems,
			Elem: &schema.Resource{
				Schema: databaseConfigurationTlsSchema(asDataSource),
			},
		},
		dbConfigInferenceFieldName: {
			Description: "Inference service configuration.",
			Type:        schema.TypeList,
			Optional:    true,
			Computed:    true,
			MaxItems:    maxItems,
			Elem: &schema.Resource{
				Schema: databaseConfigurationInferenceSchema(),
			},
		},
		dbConfigAuditLoggingFieldName: {
			Description: "Audit logging configuration for the Qdrant database.",
			Type:        schema.TypeList,
			Optional:    !asDataSource,
			Computed:    true,
			MaxItems:    maxItems,
			Elem: &schema.Resource{
				Schema: databaseConfigurationAuditLoggingSchema(asDataSource),
			},
		},
	}
}

// databaseConfigurationCollectionSchema defines the schema for collection configuration.
func databaseConfigurationCollectionSchema(asDataSource bool) map[string]*schema.Schema {
	maxItems := 1
	if asDataSource {
		maxItems = 0
	}
	return map[string]*schema.Schema{
		dbConfigCollectionReplicationFactor: {
			Type:     schema.TypeInt,
			Optional: !asDataSource,
			Computed: true,
		},
		dbConfigCollectionWriteConsistencyFactor: {
			Type:     schema.TypeInt,
			Optional: !asDataSource,
			Computed: true,
		},
		dbConfigCollectionVectorsFieldName: {
			Type:     schema.TypeList,
			Optional: !asDataSource,
			Computed: true,
			MaxItems: maxItems,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					dbConfigCollectionVectorsOnDiskFieldName: {
						Type:     schema.TypeBool,
						Optional: !asDataSource,
						Computed: true,
					},
				},
			},
		},
	}
}

// databaseConfigurationStorageSchema defines the schema for storage configuration.
func databaseConfigurationStorageSchema(asDataSource bool) map[string]*schema.Schema {
	maxItems := 1
	if asDataSource {
		maxItems = 0
	}
	return map[string]*schema.Schema{
		dbConfigStoragePerformanceFieldName: {
			Type:     schema.TypeList,
			Optional: !asDataSource,
			Computed: true,
			MaxItems: maxItems,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					dbConfigStoragePerfOptimizerCpuBudget: {
						Type:     schema.TypeInt,
						Optional: !asDataSource,
						Computed: true,
					},
					dbConfigStoragePerfAsyncScorer: {
						Description: "Enable the async scorer, which uses io_uring when rescoring. " +
							"Superseded from Qdrant v1.19.0 by the database's async I/O mode, which takes " +
							"precedence over this field. On managed cloud clusters the platform sets that " +
							"mode from Qdrant v1.20.0, so this field stops having an effect there. Below " +
							"Qdrant v1.19.0 it is still the only async I/O control and is honoured.",
						Deprecated: "Superseded from Qdrant v1.19.0 by the database's async I/O mode. " +
							"On managed cloud clusters the platform sets that mode from Qdrant v1.20.0, " +
							"so this field no longer has an effect there. It is still honoured below " +
							"Qdrant v1.19.0 and is not scheduled for removal.",
						Type:     schema.TypeBool,
						Optional: !asDataSource,
						Computed: true,
					},
				},
			},
		},
	}
}

// databaseConfigurationServiceSchema defines the schema for service configuration.
func databaseConfigurationServiceSchema(asDataSource bool) map[string]*schema.Schema {
	maxItems := 1
	if asDataSource {
		maxItems = 0
	}
	return map[string]*schema.Schema{
		dbConfigServiceApiKeyFieldName: {
			Description: "Secret to use for the main API key.",
			Type:        schema.TypeList,
			Optional:    true,
			Computed:    true,
			MaxItems:    maxItems,
			Elem:        secretKeyRefSchema(asDataSource),
		},
		dbConfigServiceReadOnlyApiKeyFieldName: {
			Description: "Secret to use for the read-only API key.",
			Type:        schema.TypeList,
			Optional:    !asDataSource,
			Computed:    true,
			MaxItems:    maxItems,
			Elem:        secretKeyRefSchema(asDataSource),
		},
		dbConfigServiceJwtRbacFieldName: {
			Type:     schema.TypeBool,
			Optional: true,
			Computed: true,
		},
		dbConfigServiceForceIncludeJwtRbacFieldName: {
			Type:       schema.TypeBool,
			Optional:   true,
			Computed:   false,
			Deprecated: "For test purposes only, do not use!",
		},
		dbConfigServiceEnableTlsFieldName: {
			Type:     schema.TypeBool,
			Optional: true,
			Computed: true,
		},
	}
}

// databaseConfigurationTlsSchema defines the schema for TLS configuration.
func databaseConfigurationTlsSchema(asDataSource bool) map[string]*schema.Schema {
	maxItems := 1
	if asDataSource {
		maxItems = 0
	}
	return map[string]*schema.Schema{
		dbConfigTlsCertFieldName: {
			Description: "Secret to use for the certificate.",
			Type:        schema.TypeList,
			Optional:    !asDataSource,
			Computed:    true,
			MaxItems:    maxItems,
			Elem:        secretKeyRefSchema(asDataSource),
		},
		dbConfigTlsKeyFieldName: {
			Description: "Secret to use for the private key.",
			Type:        schema.TypeList,
			Optional:    !asDataSource,
			Computed:    true,
			MaxItems:    maxItems,
			Elem:        secretKeyRefSchema(asDataSource),
		},
	}
}

// databaseConfigurationInferenceSchema defines the schema for inference configuration.
func databaseConfigurationInferenceSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		dbConfigInferenceEnabledFieldName: {
			Type:     schema.TypeBool,
			Optional: true,
			Computed: true,
		},
	}
}

// databaseConfigurationAuditLoggingSchema defines the schema for audit logging configuration.
func databaseConfigurationAuditLoggingSchema(asDataSource bool) map[string]*schema.Schema {
	validRotations := protoEnumNames(qcCluster.AuditLogRotation_name)
	rotation := &schema.Schema{
		Description: fmt.Sprintf("Rotation interval for audit logs. Must be one of: %s.", strings.Join(validRotations, ", ")),
		Type:        schema.TypeString,
		Optional:    !asDataSource,
		Computed:    true,
	}
	if !asDataSource {
		rotation.ValidateDiagFunc = validation.ToDiagFunc(validation.StringInSlice(validRotations, false))
	}

	validOutputs := protoEnumNames(qcCluster.AuditLogOutput_name)
	output := &schema.Schema{
		Description: fmt.Sprintf("Where audit log entries are written. Hybrid cloud clusters only; unset means file. Requires Qdrant v1.20.0 or later for any value other than file. Must be one of: %s.", strings.Join(validOutputs, ", ")),
		Type:        schema.TypeString,
		Optional:    !asDataSource,
		Computed:    true,
	}
	if !asDataSource {
		output.ValidateDiagFunc = validation.ToDiagFunc(validation.StringInSlice(validOutputs, false))
	}

	return map[string]*schema.Schema{
		dbConfigAuditLoggingEnabledFieldName: {
			Description: "If true, the cluster is configured to use audit logging.",
			Type:        schema.TypeBool,
			Optional:    !asDataSource,
			Computed:    true,
		},
		dbConfigAuditLoggingRotationFieldName: rotation,
		dbConfigAuditLoggingMaxLogFilesFieldName: {
			Description: "Maximum number of rotated audit log files to keep. Default is 7.",
			Type:        schema.TypeInt,
			Optional:    !asDataSource,
			Computed:    true,
		},
		dbConfigAuditLoggingTrustForwardedHeadersFieldName: {
			Description: "Whether to use the X-Forwarded-For header to determine the client address in audit log entries. Relevant for hybrid cloud clusters only.",
			Type:        schema.TypeBool,
			Optional:    !asDataSource,
			Computed:    true,
		},
		dbConfigAuditLoggingOutputFieldName: output,
	}
}

// clusterStorageConfigurationSchema defines the schema for cluster storage configuration.
func clusterStorageConfigurationSchema(asDataSource bool) map[string]*schema.Schema {
	validStorageTiers := protoEnumNames(commonv1.StorageTierType_name)
	storageTierType := &schema.Schema{
		Description: fmt.Sprintf("The storage performance tier for the cluster. Must be one of: %s.", strings.Join(validStorageTiers, ", ")),
		Type:        schema.TypeString,
		Optional:    !asDataSource,
		Computed:    true,
	}
	if !asDataSource {
		storageTierType.ValidateDiagFunc = validation.ToDiagFunc(validation.StringInSlice(validStorageTiers, false))
	}
	return map[string]*schema.Schema{
		clusterStorageTierTypeFieldName: storageTierType,
		clusterDatabaseStorageClassFieldName: {
			Description: "The storage class to use for the database storage, if different from the environment default. Hybrid cloud clusters only.",
			Type:        schema.TypeString,
			Optional:    !asDataSource,
			Computed:    true,
		},
		clusterSnapshotStorageClassFieldName: {
			Description: "The storage class to use for the snapshot storage, if different from the environment default. Hybrid cloud clusters only.",
			Type:        schema.TypeString,
			Optional:    !asDataSource,
			Computed:    true,
		},
		clusterVolumeSnapshotClassFieldName: {
			Description: "The volume snapshot class to use for the database storage, if different from the environment default. Hybrid cloud clusters only.",
			Type:        schema.TypeString,
			Optional:    !asDataSource,
			Computed:    true,
		},
	}
}

// secretKeyRefSchema defines the schema for a secret key reference.
func secretKeyRefSchema(asDataSource bool) *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			dbConfigSecretKeyRefSecretNameFieldName: {
				Description: "The name of the secret.",
				Type:        schema.TypeString,
				Required:    !asDataSource,
				Computed:    asDataSource,
			},
			dbConfigSecretKeyRefSecretKeyFieldName: {
				Description: "The key within the secret.",
				Type:        schema.TypeString,
				Required:    !asDataSource,
				Computed:    asDataSource,
			},
		},
	}
}

// keyValSchema defines the schema for a key-value pair.
func keyValSchema(asDataSource bool) map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"key": {
			Type:     schema.TypeString,
			Required: !asDataSource,
			Computed: asDataSource,
		},
		"value": {
			Type:     schema.TypeString,
			Required: !asDataSource,
			Computed: asDataSource,
		},
	}
}

// tolerationSchema defines the schema for a toleration.
func tolerationSchema(asDataSource bool) map[string]*schema.Schema {
	// The operator/effect strings must match the protobuf enum names; any
	// other value (e.g. the Kubernetes short forms "Exists"/"NoSchedule") is
	// silently dropped by expandTolerations, leaving the toleration without an
	// operator/effect. Validate against the enum names so a bad value fails at
	// plan time instead of producing a misconfigured cluster.
	validOperators := protoEnumNames(qcCluster.TolerationOperator_name)
	validEffects := protoEnumNames(qcCluster.TolerationEffect_name)

	operator := &schema.Schema{
		Description: fmt.Sprintf("The toleration operator. Must be one of: %s.", strings.Join(validOperators, ", ")),
		Type:        schema.TypeString,
		Optional:    !asDataSource,
		Computed:    asDataSource,
	}
	effect := &schema.Schema{
		Description: fmt.Sprintf("The toleration effect. Must be one of: %s.", strings.Join(validEffects, ", ")),
		Type:        schema.TypeString,
		Optional:    !asDataSource,
		Computed:    asDataSource,
	}
	if !asDataSource {
		operator.ValidateDiagFunc = validation.ToDiagFunc(validation.StringInSlice(validOperators, false))
		effect.ValidateDiagFunc = validation.ToDiagFunc(validation.StringInSlice(validEffects, false))
	}

	return map[string]*schema.Schema{
		tolerationKeyFieldName: {
			Type:     schema.TypeString,
			Optional: !asDataSource,
			Computed: asDataSource,
		},
		tolerationOperatorFieldName: operator,
		tolerationValueFieldName: {
			Type:     schema.TypeString,
			Optional: !asDataSource,
			Computed: asDataSource,
		},
		tolerationEffectFieldName: effect,
		tolerationSecondsFieldName: {
			Type:     schema.TypeInt,
			Optional: !asDataSource,
			Computed: asDataSource,
		},
	}
}

// protoEnumNames returns accepted protobuf enum names in deterministic order.
// Generated enum zero represents an unset value, not explicit user input.
func protoEnumNames(enumName map[int32]string) []string {
	names := make([]string, 0, len(enumName))
	for value, name := range enumName {
		if value == 0 {
			continue
		}
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func topologySpreadConstraintSchema(asDataSource bool) map[string]*schema.Schema {
	validWhenUnsatisfiable := protoEnumNames(commonv1.TopologySpreadConstraintWhenUnsatisfiable_name)
	whenUnsatisfiable := &schema.Schema{
		Description: fmt.Sprintf("Action to take when the topology spread constraint cannot be satisfied. Must be one of: %s.", strings.Join(validWhenUnsatisfiable, ", ")),
		Type:        schema.TypeString,
		Required:    !asDataSource,
		Computed:    asDataSource,
	}
	if !asDataSource {
		whenUnsatisfiable.ValidateDiagFunc = validation.ToDiagFunc(validation.StringInSlice(validWhenUnsatisfiable, false))
	}

	return map[string]*schema.Schema{
		topologySpreadConstraintMaxSkewFieldName: {
			Type:     schema.TypeInt,
			Required: !asDataSource,
			Computed: asDataSource,
		},
		topologySpreadConstraintTopologyKeyFieldName: {
			Type:     schema.TypeString,
			Required: !asDataSource,
			Computed: asDataSource,
		},
		topologySpreadConstraintWhenUnsatisfiableFieldName: whenUnsatisfiable,
	}
}

func clusterCapabilitiesSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		clusterCapabilitiesDiskExpansionFieldName: {
			Description: "Disk expansion capability.",
			Type:        schema.TypeList,
			Computed:    true,
			Elem: &schema.Resource{
				Schema: clusterCapabilityInfoSchema(),
			},
		},
		clusterCapabilitiesBackupFieldName: {
			Description: "Backup capability.",
			Type:        schema.TypeList,
			Computed:    true,
			Elem: &schema.Resource{
				Schema: clusterCapabilityInfoSchema(),
			},
		},
		clusterStatusScalabilityInfoFieldName: {
			Description: "Scalability capability.",
			Type:        schema.TypeList,
			Computed:    true,
			Elem: &schema.Resource{
				Schema: clusterScalabilityInfoSchema(),
			},
		},
	}
}

func clusterCapabilityInfoSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		clusterCapabilityStatusFieldName: {
			Description: "The status of the capability.",
			Type:        schema.TypeString,
			Computed:    true,
		},
		clusterCapabilityReasonFieldName: {
			Description: "Optional human-readable reason providing more context about the capability status.",
			Type:        schema.TypeString,
			Computed:    true,
		},
	}
}

// accountsClusterStatusSchema defines the schema for a cluster status.
func accountsClusterStatusSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		clusterStatusVersionFieldName: {
			Description: fmt.Sprintf(clusterFieldTemplate, "Version of the cluster software"),
			Type:        schema.TypeString,
			Computed:    true,
		},
		clusterStatusNodesUpFieldName: {
			Description: fmt.Sprintf(clusterFieldTemplate, "Number of cluster nodes that are up and running"),
			Type:        schema.TypeInt,
			Computed:    true,
		},
		clusterStatusRestartedAtFieldName: {
			Description: fmt.Sprintf(clusterFieldTemplate, "The date and time when the cluster was restarted"),
			Type:        schema.TypeString,
			Computed:    true,
		},
		clusterStatusPhaseFieldName: {
			Description: fmt.Sprintf(clusterFieldTemplate, "Current phase of the cluster"),
			Type:        schema.TypeString,
			Computed:    true,
		},
		clusterStatusReasonFieldName: {
			Description: fmt.Sprintf(clusterFieldTemplate, "Reason for the current phase of the cluster"),
			Type:        schema.TypeString,
			Computed:    true,
		},
		clusterStatusResourcesFieldName: {
			Description: fmt.Sprintf(clusterFieldTemplate, "The resources used by the cluster per node"),
			Type:        schema.TypeList,
			Computed:    true,
			Elem: &schema.Resource{
				Schema: clusterNodeResourcesSummarySchema(),
			},
		},
		clusterStatusScalabilityInfoFieldName: {
			Description: fmt.Sprintf(clusterFieldTemplate, "Whether the cluster can be scaled up or down"),
			Type:        schema.TypeList,
			Computed:    true,
			Deprecated:  "This field is deprecated and will be removed in a future version. Use `capabilities.0.scalability_info` instead.",
			Elem: &schema.Resource{
				Schema: clusterScalabilityInfoSchema(),
			},
		},
		clusterStatusCapabilitiesFieldName: {
			Description: fmt.Sprintf(clusterFieldTemplate, "The capabilities of the cluster"),
			Type:        schema.TypeList,
			Computed:    true,
			Elem: &schema.Resource{
				Schema: clusterCapabilitiesSchema(),
			},
		},
	}
}

// clusterNodeResourcesSummarySchema defines the schema for a cluster node resources summary.
func clusterNodeResourcesSummarySchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		clusterNodeResourcesSummaryDiskFieldName: {
			Description: "Disk resources",
			Type:        schema.TypeList,
			Computed:    true,
			Elem: &schema.Resource{
				Schema: clusterNodeResourcesSchema(),
			},
		},
		clusterNodeResourcesSummaryRamFieldName: {
			Description: "Memory resources",
			Type:        schema.TypeList,
			Computed:    true,
			Elem: &schema.Resource{
				Schema: clusterNodeResourcesSchema(),
			},
		},
		clusterNodeResourcesSummaryCpuFieldName: {
			Description: "CPU resources",
			Type:        schema.TypeList,
			Computed:    true,
			Elem: &schema.Resource{
				Schema: clusterNodeResourcesSchema(),
			},
		},
	}
}

// clusterNodeResourcesSchema defines the schema for a cluster node resources.
func clusterNodeResourcesSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		clusterNodeResourcesBaseFieldName: {
			Description: "Base resources that are part of the standard allocation for the cluster per node.",
			Type:        schema.TypeFloat,
			Computed:    true,
		},
		clusterNodeResourcesComplimentaryFieldName: {
			Description: "Complimentary resources provided to the cluster at no additional cost.",
			Type:        schema.TypeFloat,
			Computed:    true,
		},
		clusterNodeResourcesAdditionalFieldName: {
			Description: "Additional resources allocated to the cluster.",
			Type:        schema.TypeFloat,
			Computed:    true,
		},
		clusterNodeResourcesReservedFieldName: {
			Description: "The reserved is the amount used by the system, which cannot be used by the database itself.",
			Type:        schema.TypeFloat,
			Computed:    true,
		},
		clusterNodeResourcesAvailableFieldName: {
			Description: "The available is the total (base+complimentary+additional) - reserved",
			Type:        schema.TypeFloat,
			Computed:    true,
		},
	}
}

// clusterScalabilityInfoSchema defines the schema for a cluster scalability info.
func clusterScalabilityInfoSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		clusterScalabilityInfoStatusFieldName: {
			Description: "The current scalability status of the cluster.",
			Type:        schema.TypeString,
			Computed:    true,
		},
		clusterScalabilityInfoReasonFieldName: {
			Description: "Optional human-readable reason providing more context about the scalability status.",
			Type:        schema.TypeString,
			Computed:    true,
		},
	}
}

func expandCluster(d *schema.ResourceData, accountID string) (*qcCluster.Cluster, *bool, error) {
	// Check if we need to override the default
	if v, ok := d.GetOk(clusterAccountIDFieldName); ok {
		accountID = v.(string)
	}
	if accountID == "" {
		return nil, nil, fmt.Errorf("account ID not specified")
	}
	id := d.Get(clusterIdentifierFieldName)
	name := d.Get(clusterNameFieldName)
	cloudProvider := d.Get(clusterCloudProviderFieldName)
	cloudRegion := d.Get(clusterCloudRegionFieldName)

	var jwtRbac *bool
	cluster := &qcCluster.Cluster{
		Id:                    id.(string),
		Name:                  name.(string),
		CloudProviderId:       cloudProvider.(string),
		CloudProviderRegionId: cloudRegion.(string),
		AccountId:             accountID,
	}
	if v, ok := d.GetOk(clusterLabelsFieldName); ok && v != nil {
		cluster.Labels = expandKeyVal(getInterfaceSliceFromSchemaValue(v))
	}
	if v, ok := d.GetOk(clusterMarkedForDeletionAtFieldName); ok {
		cluster.DeletedAt = parseTime(v.(string))
	}
	if v, ok := d.GetOk(clusterCreatedAtFieldName); ok {
		cluster.CreatedAt = parseTime(v.(string))
	}
	if v, ok := d.GetOk(clusterPrivateRegionIDFieldName); ok {
		// Note this field has been merged with cloud-region (if provider indicates hybrid cloud)
		if cluster.CloudProviderId == hybridCloudClusterID {
			cluster.CloudProviderRegionId = v.(string)
		}
	}
	if v, ok := d.GetOk(configurationFieldName); ok {
		configuration, jwtRbacVal := expandClusterConfiguration(v.([]interface{}))
		cluster.Configuration = configuration
		jwtRbac = jwtRbacVal
	}
	if v, ok := d.GetOk(clusterURLFieldName); ok {
		cluster.State = &qcCluster.ClusterState{
			Endpoint: &qcCluster.ClusterEndpoint{
				Url: v.(string),
			},
		}
	}
	// The status is a read-only object, so no need to expand it.
	return cluster, jwtRbac, nil
}

func expandClusterConfiguration(v []interface{}) (*qcCluster.ClusterConfiguration, *bool) {
	var jwtRbac *bool
	config := &qcCluster.ClusterConfiguration{}
	for _, m := range v {
		item := m.(map[string]interface{})
		if v, ok := item[clusterLastModifiedAtFieldName]; ok {
			config.LastModifiedAt = parseTime(v.(string))
		}
		if v, ok := item[numberOfNodesFieldName]; ok {
			config.NumberOfNodes = uint32(v.(int))
		}
		if v, ok := item[clusterVersionFieldName]; ok {
			version := v.(string)
			if version != "" {
				config.Version = newPointer(v.(string))
			}
		}
		if v, ok := item[nodeConfigurationFieldName]; ok {
			packageId, additionalResources := expandNodeConfiguration(v.([]interface{}))
			config.PackageId = packageId
			config.AdditionalResources = additionalResources
		}
		if v, ok := item[databaseConfigurationFieldName]; ok {
			dbConfig, jwtRbacVal := expandDatabaseConfiguration(getInterfaceSliceFromSchemaValue(v))
			config.DatabaseConfiguration = dbConfig
			jwtRbac = jwtRbacVal
		}
		if v, ok := item[nodeSelectorFieldName]; ok {
			config.NodeSelector = expandKeyVal(getInterfaceSliceFromSchemaValue(v))
		}
		if v, ok := item[tolerationsFieldName]; ok {
			config.Tolerations = expandTolerations(getInterfaceSliceFromSchemaValue(v))
		}
		if v, ok := item[topologySpreadConstraintsFieldName]; ok {
			config.TopologySpreadConstraints = expandTopologySpreadConstraints(getInterfaceSliceFromSchemaValue(v))
		}
		if v, ok := item[annotationsFieldName]; ok {
			config.Annotations = expandKeyVal(getInterfaceSliceFromSchemaValue(v))
		}
		if v, ok := item[allowedIpSourceRangesFieldName]; ok {
			config.AllowedIpSourceRanges = setToStringSlice(v)
		}
		if v, ok := item[serviceTypeFieldName]; ok {
			st, stOK := qcCluster.ClusterServiceType_value[v.(string)]
			if stOK && st != int32(qcCluster.ClusterServiceType_CLUSTER_SERVICE_TYPE_UNSPECIFIED) {
				config.ServiceType = newPointer(qcCluster.ClusterServiceType(st))
			}
		}
		if v, ok := item[serviceAnnotationsFieldName]; ok && v != nil {
			config.ServiceAnnotations = expandKeyVal(getInterfaceSliceFromSchemaValue(v))
		}
		if v, ok := item[podLabelsFieldName]; ok && v != nil {
			config.PodLabels = expandKeyVal(getInterfaceSliceFromSchemaValue(v))
		}
		if v, ok := item[dbConfigReservedCpuPercentageFieldName]; ok {
			if percent := v.(int); percent != 0 {
				config.ReservedCpuPercentage = newPointer(uint32(percent))
			}
		}
		if v, ok := item[dbConfigReservedMemoryPercentageFieldName]; ok {
			if percent := v.(int); percent != 0 {
				config.ReservedMemoryPercentage = newPointer(uint32(percent))
			}
		}
		// Only set enum fields when they are not UNSPECIFIED to avoid sending invalid values
		if v, ok := item[dbConfigGpuTypeFieldName]; ok {
			gt, gtOK := qcCluster.ClusterConfigurationGpuType_value[v.(string)]
			if gtOK && gt != int32(qcCluster.ClusterConfigurationGpuType_CLUSTER_CONFIGURATION_GPU_TYPE_UNSPECIFIED) {
				config.GpuType = newPointer(qcCluster.ClusterConfigurationGpuType(gt))
			}
		}
		if v, ok := item[dbConfigRestartPolicyFieldName]; ok {
			rp, rpOK := qcCluster.ClusterConfigurationRestartPolicy_value[v.(string)]
			if rpOK && rp != int32(qcCluster.ClusterConfigurationRestartPolicy_CLUSTER_CONFIGURATION_RESTART_POLICY_UNSPECIFIED) {
				config.RestartPolicy = newPointer(qcCluster.ClusterConfigurationRestartPolicy(rp))
			}
		}
		if v, ok := item[dbConfigRebalanceStrategyFieldName]; ok {
			rs, rsOK := qcCluster.ClusterConfigurationRebalanceStrategy_value[v.(string)]
			if rsOK && rs != int32(qcCluster.ClusterConfigurationRebalanceStrategy_CLUSTER_CONFIGURATION_REBALANCE_STRATEGY_UNSPECIFIED) {
				config.RebalanceStrategy = newPointer(qcCluster.ClusterConfigurationRebalanceStrategy(rs))
			}
		}
		if v, ok := item[clusterStorageConfigurationFieldName]; ok {
			config.ClusterStorageConfiguration = expandClusterStorageConfiguration(v.([]interface{}))
		}
	}
	return config, jwtRbac
}

// expandClusterStorageConfiguration expands the Terraform resource data into a cluster storage configuration object.
func expandClusterStorageConfiguration(v []interface{}) *qcCluster.ClusterStorageConfiguration {
	if len(v) == 0 || v[0] == nil {
		return nil
	}
	item := v[0].(map[string]interface{})
	config := &qcCluster.ClusterStorageConfiguration{}

	if val, ok := item[clusterStorageTierTypeFieldName]; ok {
		stt, sttOK := commonv1.StorageTierType_value[val.(string)]
		if sttOK && stt != int32(commonv1.StorageTierType_STORAGE_TIER_TYPE_UNSPECIFIED) {
			config.StorageTierType = commonv1.StorageTierType(stt)
		}
	}
	// The backend clears volume_snapshot_class when it is omitted from an update,
	// so these must always be echoed back when present in state (they are Computed).
	if val, ok := item[clusterDatabaseStorageClassFieldName]; ok && val.(string) != "" {
		config.DatabaseStorageClass = newPointer(val.(string))
	}
	if val, ok := item[clusterSnapshotStorageClassFieldName]; ok && val.(string) != "" {
		config.SnapshotStorageClass = newPointer(val.(string))
	}
	if val, ok := item[clusterVolumeSnapshotClassFieldName]; ok && val.(string) != "" {
		config.VolumeSnapshotClass = newPointer(val.(string))
	}

	// If no fields were set (or only UNSPECIFIED values), return nil
	if config.StorageTierType == commonv1.StorageTierType_STORAGE_TIER_TYPE_UNSPECIFIED &&
		config.DatabaseStorageClass == nil && config.SnapshotStorageClass == nil && config.VolumeSnapshotClass == nil {
		return nil
	}

	return config
}

func expandNodeConfiguration(v []interface{}) (string, *qcCluster.AdditionalResources) {
	var packageId string
	var additionalResources *qcCluster.AdditionalResources
	for _, m := range v {
		item := m.(map[string]interface{})
		if v, ok := item[packageIDFieldName]; ok {
			packageId = v.(string)
		}
		if v, ok := item[resourceConfigurationsFieldName]; ok {
			additionalResources = expandClusterNodeResourceConfigurationsToAdditionalResources(v.([]interface{}))
		}
	}
	return packageId, additionalResources
}

func expandClusterNodeResourceConfigurationsToAdditionalResources(v []interface{}) *qcCluster.AdditionalResources {
	var result *qcCluster.AdditionalResources
	for _, m := range v {
		if result == nil {
			result = &qcCluster.AdditionalResources{}
		}
		var amount int
		var resourceType, resourceUnit string
		item := m.(map[string]interface{})
		if v, ok := item[resourceConfigurationAmountFieldName]; ok {
			amount = v.(int)
		}
		if v, ok := item[resourceConfigurationResourceTypeFieldName]; ok {
			resourceType = v.(string)
		}
		if v, ok := item[resourceConfigurationResourceUnitFieldName]; ok {
			resourceUnit = v.(string)
		}
		switch ResourceType(resourceType) {
		case ResourceTypeCpu:
			// Not supported
		case ResourceTypeRam:
			// Not supported
		case ResourceTypeComplimentaryDisk:
			// Not supported
		case ResourceTypeSnapshot:
			// Not supported
		case ResourceTypeDisk:
			// Not supported:
			if ResourceUnit(resourceUnit) == ResourceUnitGi {
				result.Disk += uint32(amount)
			}
		}
	}
	return result
}

// expandKeyVal expands a key-value pair from Terraform data.
// It expects a slice of interfaces, typically from a TypeList or a converted TypeSet.
func expandKeyVal(v []interface{}) []*commonv1.KeyValue {
	var result []*commonv1.KeyValue
	for _, m := range v {
		item := m.(map[string]interface{})
		result = append(result, &commonv1.KeyValue{
			Key:   item["key"].(string),
			Value: item["value"].(string),
		})
	}
	return result
}

// expandTolerations expands tolerations from Terraform data.
// It expects a slice of interfaces, typically from a TypeList or a converted TypeSet.
func expandTolerations(v []interface{}) []*qcCluster.Toleration {
	var result []*qcCluster.Toleration
	for _, m := range v {
		item := m.(map[string]interface{})
		toleration := &qcCluster.Toleration{}
		// key/value are always present in the set element map (as ""), so only
		// set the pointers when non-empty. In particular, sending an empty
		// value pointer makes the API reject the toleration when the operator
		// is Exists ("value must not be set when operator is Exists").
		if v, ok := item[tolerationKeyFieldName].(string); ok && v != "" {
			toleration.Key = newPointer(v)
		}
		if v, ok := item[tolerationValueFieldName].(string); ok && v != "" {
			toleration.Value = newPointer(v)
		}
		if op, ok := item[tolerationOperatorFieldName]; ok {
			opVal, opOk := qcCluster.TolerationOperator_value[op.(string)]
			if opOk {
				toleration.Operator = newPointer(qcCluster.TolerationOperator(opVal))
			}
		}
		if eff, ok := item[tolerationEffectFieldName]; ok {
			effVal, effOk := qcCluster.TolerationEffect_value[eff.(string)]
			if effOk {
				toleration.Effect = newPointer(qcCluster.TolerationEffect(effVal))
			}
		}
		if sec, ok := item[tolerationSecondsFieldName]; ok {
			if secInt := sec.(int); secInt > 0 {
				toleration.TolerationSeconds = newPointer(uint64(secInt))
			}
		}
		result = append(result, toleration)
	}
	return result
}

// expandTopologySpreadConstraints expands topology spread constraints from Terraform data.
func expandTopologySpreadConstraints(v []interface{}) []*commonv1.TopologySpreadConstraint {
	var result []*commonv1.TopologySpreadConstraint
	for _, m := range v {
		item := m.(map[string]interface{})
		constraint := &commonv1.TopologySpreadConstraint{}
		if v, ok := item[topologySpreadConstraintMaxSkewFieldName]; ok {
			constraint.MaxSkew = newPointer(int32(v.(int)))
		}
		if v, ok := item[topologySpreadConstraintTopologyKeyFieldName]; ok {
			constraint.TopologyKey = v.(string)
		}
		if v, ok := item[topologySpreadConstraintWhenUnsatisfiableFieldName]; ok {
			vVal, vOk := commonv1.TopologySpreadConstraintWhenUnsatisfiable_value[v.(string)]
			if vOk {
				constraint.WhenUnsatisfiable = newPointer(commonv1.TopologySpreadConstraintWhenUnsatisfiable(vVal))
			}
		}
		result = append(result, constraint)
	}
	return result
}

// flattenClusters creates an interface from a list of clusters for easy storage in Terraform.
func flattenClusters(clusters []*qcCluster.Cluster) []interface{} {
	var flattenedClusters []interface{}
	for _, cluster := range clusters {
		flattenedClusters = append(flattenedClusters, flattenCluster(cluster))
	}
	return flattenedClusters
}

// flattenCluster creates a map from a cluster for easy storage in Terraform.
func flattenCluster(cluster *qcCluster.Cluster) map[string]interface{} {
	var privateRegionIdStr string
	if cluster.CloudProviderId == hybridCloudClusterID {
		// For backewards compatibility extract the region ID into separate field.
		privateRegionIdStr = cluster.GetCloudProviderRegionId()
	}
	var jwtRbac *bool
	if cluster.State != nil {
		jwtRbac = &cluster.State.JwtRbac
	}
	return map[string]interface{}{
		clusterIdentifierFieldName:          cluster.GetId(),
		clusterCreatedAtFieldName:           formatTime(cluster.GetCreatedAt()),
		clusterAccountIDFieldName:           cluster.GetAccountId(),
		clusterNameFieldName:                cluster.GetName(),
		clusterLabelsFieldName:              flattenKeyVal(cluster.GetLabels()),
		clusterCloudProviderFieldName:       cluster.GetCloudProviderId(),
		clusterCloudRegionFieldName:         cluster.GetCloudProviderRegionId(),
		clusterPrivateRegionIDFieldName:     privateRegionIdStr,
		clusterMarkedForDeletionAtFieldName: formatTime(cluster.GetDeletedAt()),
		clusterURLFieldName:                 cluster.GetState().GetEndpoint().GetUrl(),
		configurationFieldName:              flattenClusterConfiguration(cluster.GetConfiguration(), jwtRbac),
		clusterStatusFieldName:              flattenClusterState(cluster.GetState()),
	}
}

// flattenClusterConfiguration creates a map from a cluster configuration for easy storage in Terraform.
func flattenClusterConfiguration(clusterConfig *qcCluster.ClusterConfiguration, jwtRbac *bool) []interface{} {
	if clusterConfig == nil {
		return []interface{}{}
	}
	config := map[string]interface{}{
		clusterVersionFieldName:            clusterConfig.GetVersion(),
		clusterLastModifiedAtFieldName:     formatTime(clusterConfig.GetLastModifiedAt()),
		numberOfNodesFieldName:             int(clusterConfig.GetNumberOfNodes()),
		nodeConfigurationFieldName:         flattenNodeConfiguration(clusterConfig.GetPackageId(), clusterConfig.GetAdditionalResources()),
		databaseConfigurationFieldName:     flattenDatabaseConfiguration(clusterConfig.GetDatabaseConfiguration(), jwtRbac),
		nodeSelectorFieldName:              flattenKeyVal(clusterConfig.GetNodeSelector()),
		tolerationsFieldName:               flattenTolerations(clusterConfig.GetTolerations()),
		topologySpreadConstraintsFieldName: flattenTopologySpreadConstraints(clusterConfig.GetTopologySpreadConstraints()),
		annotationsFieldName:               flattenKeyVal(clusterConfig.GetAnnotations()),
		allowedIpSourceRangesFieldName:     clusterConfig.GetAllowedIpSourceRanges(),
		serviceAnnotationsFieldName:        flattenKeyVal(clusterConfig.GetServiceAnnotations()),
		podLabelsFieldName:                 flattenKeyVal(clusterConfig.GetPodLabels()),
	}

	// Only set enum fields when they are not UNSPECIFIED to avoid perpetual diffs
	if serviceType := clusterConfig.GetServiceType(); serviceType != qcCluster.ClusterServiceType_CLUSTER_SERVICE_TYPE_UNSPECIFIED {
		config[serviceTypeFieldName] = serviceType.String()
	}
	if gpuType := clusterConfig.GetGpuType(); gpuType != qcCluster.ClusterConfigurationGpuType_CLUSTER_CONFIGURATION_GPU_TYPE_UNSPECIFIED {
		config[dbConfigGpuTypeFieldName] = gpuType.String()
	}
	if restartPolicy := clusterConfig.GetRestartPolicy(); restartPolicy != qcCluster.ClusterConfigurationRestartPolicy_CLUSTER_CONFIGURATION_RESTART_POLICY_UNSPECIFIED {
		config[dbConfigRestartPolicyFieldName] = restartPolicy.String()
	}
	if rebalanceStrategy := clusterConfig.GetRebalanceStrategy(); rebalanceStrategy != qcCluster.ClusterConfigurationRebalanceStrategy_CLUSTER_CONFIGURATION_REBALANCE_STRATEGY_UNSPECIFIED {
		config[dbConfigRebalanceStrategyFieldName] = rebalanceStrategy.String()
	}
	if v := flattenClusterStorageConfiguration(clusterConfig.GetClusterStorageConfiguration()); v != nil {
		config[clusterStorageConfigurationFieldName] = v
	}

	if clusterConfig.ReservedCpuPercentage != nil {
		config[dbConfigReservedCpuPercentageFieldName] = int(clusterConfig.GetReservedCpuPercentage())
	}
	if clusterConfig.ReservedMemoryPercentage != nil {
		config[dbConfigReservedMemoryPercentageFieldName] = int(clusterConfig.GetReservedMemoryPercentage())
	}

	return []interface{}{config}
}

// flattenNodeConfiguration creates a map from a packageID and additional resources for easy storage in Terraform.
// Note the TF structure is kept backwards compatible with the OpenAPI v1, so we need to map a bit here.
func flattenNodeConfiguration(packageID string, additionalResources *qcCluster.AdditionalResources) []interface{} {
	return []interface{}{
		map[string]interface{}{
			packageIDFieldName:              packageID,
			resourceConfigurationsFieldName: flattenResourceConfigurationsFromAdditionalResources(additionalResources),
		},
	}
}

// flattenResourceConfigurations flattens the resource configurations data into a format that Terraform can understand.
func flattenResourceConfigurationsFromAdditionalResources(additionalResources *qcCluster.AdditionalResources) []interface{} {
	var flattenedResourceConfigurations []interface{}
	if additionalResources.GetDisk() > 0 {
		flattenedResourceConfigurations = append(flattenedResourceConfigurations, map[string]interface{}{
			fieldAmount:       int(additionalResources.GetDisk()),
			fieldResourceType: string(ResourceTypeDisk),
			fieldResourceUnit: string(ResourceUnitGi),
		})
	}
	return flattenedResourceConfigurations
}

// flattenKeyVal flattens a key-value pair for storage in Terraform.
func flattenKeyVal(kvs []*commonv1.KeyValue) []interface{} {
	var result []interface{}
	for _, kv := range kvs {
		result = append(result, map[string]interface{}{
			"key":   kv.GetKey(),
			"value": kv.GetValue(),
		})
	}
	return result
}

// flattenTolerations flattens tolerations for storage in Terraform.
func flattenTolerations(tolerations []*qcCluster.Toleration) []interface{} {
	var result []interface{}
	for _, t := range tolerations {
		tolerationMap := map[string]interface{}{}
		if t.Key != nil {
			tolerationMap[tolerationKeyFieldName] = t.GetKey()
		}
		if t.Value != nil {
			tolerationMap[tolerationValueFieldName] = t.GetValue()
		}
		if t.Operator != nil {
			tolerationMap[tolerationOperatorFieldName] = t.GetOperator().String()
		}
		if t.Effect != nil {
			tolerationMap[tolerationEffectFieldName] = t.GetEffect().String()
		}
		if t.TolerationSeconds != nil {
			tolerationMap[tolerationSecondsFieldName] = int(t.GetTolerationSeconds())
		}
		result = append(result, tolerationMap)
	}
	return result
}

// flattenTopologySpreadConstraints flattens topology spread constraints for storage in Terraform.
func flattenTopologySpreadConstraints(constraints []*commonv1.TopologySpreadConstraint) []interface{} {
	var result []interface{}
	for _, c := range constraints {
		constraintMap := map[string]interface{}{}
		if c.MaxSkew != nil {
			constraintMap[topologySpreadConstraintMaxSkewFieldName] = int(c.GetMaxSkew())
		}
		if c.TopologyKey != "" {
			constraintMap[topologySpreadConstraintTopologyKeyFieldName] = c.GetTopologyKey()
		}
		if c.WhenUnsatisfiable != nil {
			constraintMap[topologySpreadConstraintWhenUnsatisfiableFieldName] = c.GetWhenUnsatisfiable().String()
		}
		result = append(result, constraintMap)
	}
	return result
}

// flattenClusterStorageConfiguration flattens the cluster storage configuration for storage in Terraform.
func flattenClusterStorageConfiguration(storageConfig *qcCluster.ClusterStorageConfiguration) []interface{} {
	if storageConfig == nil {
		return nil
	}

	m := make(map[string]interface{})

	// Only set storage_tier_type when it's not UNSPECIFIED to avoid perpetual diffs
	if storageTierType := storageConfig.GetStorageTierType(); storageTierType != commonv1.StorageTierType_STORAGE_TIER_TYPE_UNSPECIFIED {
		m[clusterStorageTierTypeFieldName] = storageTierType.String()
	}
	if v := storageConfig.GetDatabaseStorageClass(); v != "" {
		m[clusterDatabaseStorageClassFieldName] = v
	}
	if v := storageConfig.GetSnapshotStorageClass(); v != "" {
		m[clusterSnapshotStorageClassFieldName] = v
	}
	if v := storageConfig.GetVolumeSnapshotClass(); v != "" {
		m[clusterVolumeSnapshotClassFieldName] = v
	}

	// If no fields were set (all UNSPECIFIED or nil), return nil
	if len(m) == 0 {
		return nil
	}

	return []interface{}{m}
}

// expandDatabaseConfiguration expands the Terraform resource data into a database configuration object.
func expandDatabaseConfiguration(v []interface{}) (*qcCluster.DatabaseConfiguration, *bool) {
	if len(v) == 0 || v[0] == nil {
		return nil, nil
	}
	var jwtRbac *bool
	item := v[0].(map[string]interface{})
	config := &qcCluster.DatabaseConfiguration{}

	if val, ok := item[dbConfigCollectionFieldName]; ok {
		config.Collection = expandDatabaseConfigurationCollection(val.([]interface{}))
	}
	if val, ok := item[dbConfigStorageFieldName]; ok {
		config.Storage = expandDatabaseConfigurationStorage(val.([]interface{}))
	}
	if val, ok := item[dbConfigServiceFieldName]; ok {
		service, jwtRbacVal := expandDatabaseConfigurationService(val.([]interface{}))
		config.Service = service
		jwtRbac = jwtRbacVal
	}
	if val, ok := item[dbConfigLogLevelFieldName]; ok {
		strVal := val.(string)
		if strVal != "" {
			config.LogLevel = newPointer(qcCluster.DatabaseConfigurationLogLevel(qcCluster.DatabaseConfigurationLogLevel_value[strVal]))
		}
	}
	if val, ok := item[dbConfigTlsFieldName]; ok {
		config.Tls = expandDatabaseConfigurationTls(val.([]interface{}))
	}
	if val, ok := item[dbConfigInferenceFieldName]; ok {
		config.Inference = expandDatabaseConfigurationInference(val.([]interface{}))
	}
	if val, ok := item[dbConfigAuditLoggingFieldName]; ok {
		config.AuditLogging = expandDatabaseConfigurationAuditLogging(val.([]interface{}))
	}

	return config, jwtRbac
}

// expandDatabaseConfigurationCollection expands collection configuration from Terraform data.
func expandDatabaseConfigurationCollection(v []interface{}) *qcCluster.DatabaseConfigurationCollection {
	if len(v) == 0 || v[0] == nil {
		return nil
	}
	collItem := v[0].(map[string]interface{})
	collConfig := &qcCluster.DatabaseConfigurationCollection{}
	if v, ok := collItem[dbConfigCollectionReplicationFactor]; ok {
		val := uint32(v.(int))
		if val > 0 {
			collConfig.ReplicationFactor = &val
		}
	}
	if v, ok := collItem[dbConfigCollectionWriteConsistencyFactor]; ok {
		val := int32(v.(int))
		if val > 0 {
			collConfig.WriteConsistencyFactor = &val
		}
	}
	if v, ok := collItem[dbConfigCollectionVectorsFieldName]; ok && len(v.([]interface{})) > 0 {
		vecItem := v.([]interface{})[0].(map[string]interface{})
		if onDisk, ok := vecItem[dbConfigCollectionVectorsOnDiskFieldName]; ok {
			collConfig.Vectors = &qcCluster.DatabaseConfigurationCollectionVectors{
				OnDisk: newPointer(onDisk.(bool)),
			}
		}
	}
	return collConfig
}

// expandDatabaseConfigurationStorage expands storage configuration from Terraform data.
func expandDatabaseConfigurationStorage(v []interface{}) *qcCluster.DatabaseConfigurationStorage {
	if len(v) == 0 || v[0] == nil {
		return nil
	}
	storageItem := v[0].(map[string]interface{})
	storageConfig := &qcCluster.DatabaseConfigurationStorage{}
	if v, ok := storageItem[dbConfigStoragePerformanceFieldName]; ok && len(v.([]interface{})) > 0 {
		perfItem := v.([]interface{})[0].(map[string]interface{})
		perfConfig := &qcCluster.DatabaseConfigurationStoragePerformance{}
		if budget, ok := perfItem[dbConfigStoragePerfOptimizerCpuBudget]; ok {
			perfConfig.OptimizerCpuBudget = newPointer(int32(budget.(int)))
		}
		if scorer, ok := perfItem[dbConfigStoragePerfAsyncScorer]; ok {
			perfConfig.AsyncScorer = newPointer(scorer.(bool)) //nolint:staticcheck // SA1019: async_scorer is deprecated in the API but still honored below Qdrant v1.19.0.
		}
		storageConfig.Performance = perfConfig
	}
	return storageConfig
}

// expandDatabaseConfigurationService expands service configuration from Terraform data.
// It returns the service configuration object and a separate boolean pointer for JWT RBAC.
// The JWT RBAC flag is handled separately because handling it is a distinct operation.
func expandDatabaseConfigurationService(v []interface{}) (*qcCluster.DatabaseConfigurationService, *bool) {
	if len(v) == 0 || v[0] == nil {
		return nil, nil
	}
	var jwtRbac *bool
	serviceItem := v[0].(map[string]interface{})
	serviceConfig := &qcCluster.DatabaseConfigurationService{}
	if v, ok := serviceItem[dbConfigServiceApiKeyFieldName]; ok {
		serviceConfig.ApiKey = expandSecretKeyRef(v.([]interface{}))
	}
	if v, ok := serviceItem[dbConfigServiceReadOnlyApiKeyFieldName]; ok {
		serviceConfig.ReadOnlyApiKey = expandSecretKeyRef(v.([]interface{}))
	}
	// The JWT RBAC setting is handled specially because enabling or disabling it involves a distinct API operation.
	if v, ok := serviceItem[dbConfigServiceJwtRbacFieldName]; ok {
		f, ok := serviceItem[dbConfigServiceForceIncludeJwtRbacFieldName]
		if v.(bool) || ok && f.(bool) {
			jwtRbac = newPointer(v.(bool))
		}
	}
	if v, ok := serviceItem[dbConfigServiceEnableTlsFieldName]; ok {
		serviceConfig.EnableTls = newPointer(v.(bool))
	}
	return serviceConfig, jwtRbac
}

// expandDatabaseConfigurationTls expands TLS configuration from Terraform data.
func expandDatabaseConfigurationTls(v []interface{}) *qcCluster.DatabaseConfigurationTls {
	if len(v) == 0 || v[0] == nil {
		return nil
	}
	tlsItem := v[0].(map[string]interface{})
	tlsConfig := &qcCluster.DatabaseConfigurationTls{}
	if v, ok := tlsItem[dbConfigTlsCertFieldName]; ok {
		tlsConfig.Cert = expandSecretKeyRef(v.([]interface{}))
	}
	if v, ok := tlsItem[dbConfigTlsKeyFieldName]; ok {
		tlsConfig.Key = expandSecretKeyRef(v.([]interface{}))
	}
	return tlsConfig
}

// expandDatabaseConfigurationInference expands inference configuration from Terraform data.
func expandDatabaseConfigurationInference(v []interface{}) *qcCluster.DatabaseConfigurationInference {
	if len(v) == 0 || v[0] == nil {
		return nil
	}
	infItem := v[0].(map[string]interface{})
	if enabled, ok := infItem[dbConfigInferenceEnabledFieldName]; ok {
		return &qcCluster.DatabaseConfigurationInference{Enabled: enabled.(bool)}
	}
	return nil
}

// expandDatabaseConfigurationAuditLogging expands audit logging configuration from Terraform data.
func expandDatabaseConfigurationAuditLogging(v []interface{}) *qcCluster.DatabaseConfigurationAuditLogging {
	if len(v) == 0 || v[0] == nil {
		return nil
	}
	item := v[0].(map[string]interface{})
	auditConfig := &qcCluster.DatabaseConfigurationAuditLogging{}
	if enabled, ok := item[dbConfigAuditLoggingEnabledFieldName]; ok {
		auditConfig.Enabled = enabled.(bool)
	}
	if rotation, ok := item[dbConfigAuditLoggingRotationFieldName]; ok {
		strVal := rotation.(string)
		if strVal != "" {
			r, rOK := qcCluster.AuditLogRotation_value[strVal]
			if rOK && r != int32(qcCluster.AuditLogRotation_AUDIT_LOG_ROTATION_UNSPECIFIED) {
				auditConfig.Rotation = newPointer(qcCluster.AuditLogRotation(r))
			}
		}
	}
	if maxFiles, ok := item[dbConfigAuditLoggingMaxLogFilesFieldName]; ok {
		if val := uint32(maxFiles.(int)); val > 0 {
			auditConfig.MaxLogFiles = &val
		}
	}
	if trust, ok := item[dbConfigAuditLoggingTrustForwardedHeadersFieldName]; ok {
		auditConfig.TrustForwardedHeaders = newPointer(trust.(bool))
	}
	if output, ok := item[dbConfigAuditLoggingOutputFieldName]; ok {
		strVal := output.(string)
		if strVal != "" {
			o, oOK := qcCluster.AuditLogOutput_value[strVal]
			if oOK && o != int32(qcCluster.AuditLogOutput_AUDIT_LOG_OUTPUT_UNSPECIFIED) {
				auditConfig.Output = newPointer(qcCluster.AuditLogOutput(o))
			}
		}
	}
	return auditConfig
}

// expandSecretKeyRef expands a secret key reference from Terraform data.
func expandSecretKeyRef(v []interface{}) *commonv1.SecretKeyRef {
	if len(v) == 0 || v[0] == nil {
		return nil
	}
	item := v[0].(map[string]interface{})
	return &commonv1.SecretKeyRef{
		Name: item[dbConfigSecretKeyRefSecretNameFieldName].(string),
		Key:  item[dbConfigSecretKeyRefSecretKeyFieldName].(string),
	}
}

// flattenDatabaseConfiguration flattens the database configuration for storage in Terraform.
func flattenDatabaseConfiguration(config *qcCluster.DatabaseConfiguration, jwtRbac *bool) []interface{} {
	if config == nil {
		return []interface{}{}
	}

	m := make(map[string]interface{})

	if v := flattenDatabaseConfigurationCollection(config.GetCollection()); v != nil {
		m[dbConfigCollectionFieldName] = v
	}
	if v := flattenDatabaseConfigurationStorage(config.GetStorage()); v != nil {
		m[dbConfigStorageFieldName] = v
	}
	if v := flattenDatabaseConfigurationService(config.GetService(), jwtRbac); v != nil {
		m[dbConfigServiceFieldName] = v
	}
	if v := flattenDatabaseConfigurationTls(config.GetTls()); v != nil {
		m[dbConfigTlsFieldName] = v
	}
	if config.LogLevel != nil {
		m[dbConfigLogLevelFieldName] = config.GetLogLevel().String()
	}
	if v := flattenDatabaseConfigurationInference(config.GetInference()); v != nil {
		m[dbConfigInferenceFieldName] = v
	}
	if v := flattenDatabaseConfigurationAuditLogging(config.GetAuditLogging()); v != nil {
		m[dbConfigAuditLoggingFieldName] = v
	}

	return []interface{}{m}
}

// flattenDatabaseConfigurationCollection flattens collection configuration for storage in Terraform.
func flattenDatabaseConfigurationCollection(coll *qcCluster.DatabaseConfigurationCollection) []interface{} {
	if coll == nil {
		return nil
	}
	collMap := map[string]interface{}{}
	if coll.ReplicationFactor != nil {
		collMap[dbConfigCollectionReplicationFactor] = int(coll.GetReplicationFactor())
	}
	if coll.WriteConsistencyFactor != nil {
		collMap[dbConfigCollectionWriteConsistencyFactor] = int(coll.GetWriteConsistencyFactor())
	}
	if vec := coll.GetVectors(); vec != nil && vec.OnDisk != nil {
		collMap[dbConfigCollectionVectorsFieldName] = []interface{}{
			map[string]interface{}{
				dbConfigCollectionVectorsOnDiskFieldName: vec.GetOnDisk(),
			},
		}
	}
	return []interface{}{collMap}
}

// flattenDatabaseConfigurationStorage flattens storage configuration for storage in Terraform.
func flattenDatabaseConfigurationStorage(storage *qcCluster.DatabaseConfigurationStorage) []interface{} {
	if storage == nil {
		return nil
	}
	storageMap := make(map[string]interface{})
	if perf := storage.GetPerformance(); perf != nil {
		perfMap := make(map[string]interface{})
		if perf.OptimizerCpuBudget != nil {
			perfMap[dbConfigStoragePerfOptimizerCpuBudget] = int(perf.GetOptimizerCpuBudget())
		}
		if perf.AsyncScorer != nil { //nolint:staticcheck // SA1019: async_scorer is deprecated in the API but still honored below Qdrant v1.19.0.
			perfMap[dbConfigStoragePerfAsyncScorer] = perf.GetAsyncScorer() //nolint:staticcheck // SA1019: async_scorer is deprecated in the API but still honored below Qdrant v1.19.0.
		}
		if len(perfMap) > 0 {
			storageMap[dbConfigStoragePerformanceFieldName] = []interface{}{perfMap}
		}
	}
	if len(storageMap) == 0 {
		return nil
	}
	return []interface{}{storageMap}
}

// flattenDatabaseConfigurationService flattens service configuration for storage in Terraform.
func flattenDatabaseConfigurationService(service *qcCluster.DatabaseConfigurationService, jwtRbac *bool) []interface{} {
	if service == nil {
		return nil
	}
	serviceMap := map[string]interface{}{
		dbConfigServiceApiKeyFieldName:         flattenSecretKeyRef(service.GetApiKey()),
		dbConfigServiceReadOnlyApiKeyFieldName: flattenSecretKeyRef(service.GetReadOnlyApiKey()),
	}
	if jwtRbac != nil {
		serviceMap[dbConfigServiceJwtRbacFieldName] = *jwtRbac
	}
	if v := service.EnableTls; v != nil {
		serviceMap[dbConfigServiceEnableTlsFieldName] = *v
	}
	return []interface{}{serviceMap}
}

// flattenDatabaseConfigurationTls flattens TLS configuration for storage in Terraform.
func flattenDatabaseConfigurationTls(tls *qcCluster.DatabaseConfigurationTls) []interface{} {
	if tls == nil {
		return nil
	}
	return []interface{}{
		map[string]interface{}{
			dbConfigTlsCertFieldName: flattenSecretKeyRef(tls.GetCert()),
			dbConfigTlsKeyFieldName:  flattenSecretKeyRef(tls.GetKey()),
		},
	}
}

// flattenDatabaseConfigurationInference flattens inference configuration for storage in Terraform.
func flattenDatabaseConfigurationInference(inference *qcCluster.DatabaseConfigurationInference) []interface{} {
	if inference == nil {
		return nil
	}
	return []interface{}{
		map[string]interface{}{
			dbConfigInferenceEnabledFieldName: inference.GetEnabled(),
		},
	}
}

// flattenDatabaseConfigurationAuditLogging flattens audit logging configuration for storage in Terraform.
func flattenDatabaseConfigurationAuditLogging(auditLogging *qcCluster.DatabaseConfigurationAuditLogging) []interface{} {
	if auditLogging == nil {
		return nil
	}
	m := map[string]interface{}{
		dbConfigAuditLoggingEnabledFieldName: auditLogging.GetEnabled(),
	}
	if auditLogging.Rotation != nil {
		rotation := auditLogging.GetRotation()
		if rotation != qcCluster.AuditLogRotation_AUDIT_LOG_ROTATION_UNSPECIFIED {
			m[dbConfigAuditLoggingRotationFieldName] = rotation.String()
		}
	}
	if auditLogging.MaxLogFiles != nil {
		m[dbConfigAuditLoggingMaxLogFilesFieldName] = int(auditLogging.GetMaxLogFiles())
	}
	if auditLogging.TrustForwardedHeaders != nil {
		m[dbConfigAuditLoggingTrustForwardedHeadersFieldName] = auditLogging.GetTrustForwardedHeaders()
	}
	if auditLogging.Output != nil {
		output := auditLogging.GetOutput()
		if output != qcCluster.AuditLogOutput_AUDIT_LOG_OUTPUT_UNSPECIFIED {
			m[dbConfigAuditLoggingOutputFieldName] = output.String()
		}
	}
	return []interface{}{m}
}

// flattenSecretKeyRef flattens a secret key reference for storage in Terraform.
func flattenSecretKeyRef(ref *commonv1.SecretKeyRef) []interface{} {
	if ref == nil {
		return []interface{}{}
	}
	return []interface{}{
		map[string]interface{}{
			dbConfigSecretKeyRefSecretNameFieldName: ref.GetName(),
			dbConfigSecretKeyRefSecretKeyFieldName:  ref.GetKey(),
		},
	}
}

// flattenClusterState creates a map from a cluster state for easy storage in Terraform.
func flattenClusterState(state *qcCluster.ClusterState) []interface{} {
	if state == nil {
		return []interface{}{}
	}
	return []interface{}{
		map[string]interface{}{
			clusterStatusVersionFieldName:         state.GetVersion(),
			clusterStatusNodesUpFieldName:         int(state.GetNodesUp()),
			clusterStatusRestartedAtFieldName:     formatTime(state.GetRestartedAt()),
			clusterStatusPhaseFieldName:           state.GetPhase().String(),
			clusterStatusReasonFieldName:          state.GetReason(),
			clusterStatusResourcesFieldName:       flattenClusterNodeResourcesSummary(state.GetResources()),
			clusterStatusScalabilityInfoFieldName: flattenClusterScalabilityInfo(state.GetCapabilities().GetScalabilityInfo()),
			clusterStatusCapabilitiesFieldName:    flattenClusterCapabilities(state.GetCapabilities()),
		},
	}
}

// flattenClusterNodeResourcesSummary creates a map from a cluster node resources summary for easy storage in Terraform.
func flattenClusterNodeResourcesSummary(summary *qcCluster.ClusterNodeResourcesSummary) []interface{} {
	if summary == nil {
		return []interface{}{}
	}
	return []interface{}{
		map[string]interface{}{
			clusterNodeResourcesSummaryDiskFieldName: flattenClusterNodeResources(summary.GetDisk()),
			clusterNodeResourcesSummaryRamFieldName:  flattenClusterNodeResources(summary.GetRam()),
			clusterNodeResourcesSummaryCpuFieldName:  flattenClusterNodeResources(summary.GetCpu()),
		},
	}
}

// flattenClusterNodeResources creates a map from a cluster node resources for easy storage in Terraform.
func flattenClusterNodeResources(resources *qcCluster.ClusterNodeResources) []interface{} {
	if resources == nil {
		return []interface{}{}
	}
	return []interface{}{
		map[string]interface{}{
			clusterNodeResourcesBaseFieldName:          resources.GetBase(),
			clusterNodeResourcesComplimentaryFieldName: resources.GetComplimentary(),
			clusterNodeResourcesAdditionalFieldName:    resources.GetAdditional(),
			clusterNodeResourcesReservedFieldName:      resources.GetReserved(),
			clusterNodeResourcesAvailableFieldName:     resources.GetAvailable(),
		},
	}
}

// flattenClusterCapabilities creates a map from a cluster capabilities for easy storage in Terraform.
func flattenClusterCapabilities(capabilities *qcCluster.ClusterCapabilities) []interface{} {
	if capabilities == nil {
		return []interface{}{}
	}
	return []interface{}{
		map[string]interface{}{
			clusterCapabilitiesDiskExpansionFieldName: flattenDiskExpansionInfo(capabilities.GetDiskExpansion()),
			clusterCapabilitiesBackupFieldName:        flattenBackupInfo(capabilities.GetBackup()),
			clusterStatusScalabilityInfoFieldName:     flattenClusterScalabilityInfo(capabilities.GetScalabilityInfo()),
		},
	}
}

func flattenDiskExpansionInfo(info *qcCluster.ClusterDiskExpansionSupportInfo) []interface{} {
	if info == nil {
		return []interface{}{}
	}
	return []interface{}{
		map[string]interface{}{
			clusterCapabilityStatusFieldName: info.GetStatus().String(),
			clusterCapabilityReasonFieldName: info.GetReason(),
		},
	}
}

func flattenBackupInfo(info *qcCluster.ClusterBackupSupportInfo) []interface{} {
	if info == nil {
		return []interface{}{}
	}
	return []interface{}{
		map[string]interface{}{
			clusterCapabilityStatusFieldName: info.GetStatus().String(),
			clusterCapabilityReasonFieldName: info.GetReason(),
		},
	}
}

// flattenClusterScalabilityInfo creates a map from a cluster scalability info for easy storage in Terraform.
func flattenClusterScalabilityInfo(info *qcCluster.ClusterScalabilityInfo) []interface{} {
	if info == nil {
		return []interface{}{}
	}
	return []interface{}{
		map[string]interface{}{
			clusterScalabilityInfoStatusFieldName: info.GetStatus().String(),
			clusterScalabilityInfoReasonFieldName: info.GetReason(),
		},
	}
}
