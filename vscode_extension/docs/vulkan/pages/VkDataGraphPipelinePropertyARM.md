[**VkDataGraphPipelinePropertyARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelinePropertyARM.html) — Enumeration describing the properties of a data graph pipeline that can be queried

Possible values of [VkDataGraphPipelinePropertyQueryResultARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelinePropertyQueryResultARM.html)::`property`, specifying the property of the data graph pipeline being queried, are:

```c
// Provided by VK_ARM_data_graph
typedef enum VkDataGraphPipelinePropertyARM {
    VK_DATA_GRAPH_PIPELINE_PROPERTY_CREATION_LOG_ARM = 0,
    VK_DATA_GRAPH_PIPELINE_PROPERTY_IDENTIFIER_ARM = 1,
  // Provided by VK_ARM_data_graph_neural_accelerator_statistics
    VK_DATA_GRAPH_PIPELINE_PROPERTY_NEURAL_ACCELERATOR_DEBUG_DATABASE_ARM = 1000676000,
  // Provided by VK_ARM_data_graph_neural_accelerator_statistics
    VK_DATA_GRAPH_PIPELINE_PROPERTY_NEURAL_ACCELERATOR_STATISTICS_INFO_ARM = 1000676001,
} VkDataGraphPipelinePropertyARM;
```

## Description

- [VK\_DATA\_GRAPH\_PIPELINE\_PROPERTY\_CREATION\_LOG\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelinePropertyARM.html) corresponds to a human-readable log produced during the creation of a data graph pipeline. It **may** contain information about errors encountered during the creation or other information generally useful for debugging. This property **can** be queried for any data graph pipeline.
- [VK\_DATA\_GRAPH\_PIPELINE\_PROPERTY\_IDENTIFIER\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelinePropertyARM.html) corresponds to an opaque identifier for the data graph pipeline. It **can** be used to create a graph pipeline from a pipeline cache without the need to provide any creation data beyond the identifier, using a [VkDataGraphPipelineIdentifierCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineIdentifierCreateInfoARM.html) structure.
- [VK\_DATA\_GRAPH\_PIPELINE\_PROPERTY\_NEURAL\_ACCELERATOR\_DEBUG\_DATABASE\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelinePropertyARM.html) corresponds to opaque debug information that **can** be queried for any data graph pipeline.
- [VK\_DATA\_GRAPH\_PIPELINE\_PROPERTY\_NEURAL\_ACCELERATOR\_STATISTICS\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelinePropertyARM.html) corresponds to opaque information about neural statistics that **can** be queried for any data graph pipeline that was created with a [VkDataGraphPipelineSessionNeuralStatisticsCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionNeuralStatisticsCreateInfoARM.html) structure whose `allowNeuralStatistics` was [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) included in the `pNext` chain of [VkDataGraphPipelineCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineCreateInfoARM.html).

## See Also

[VK\_ARM\_data\_graph](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph.html), [VkDataGraphPipelinePropertyQueryResultARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelinePropertyQueryResultARM.html), [vkGetDataGraphPipelineAvailablePropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDataGraphPipelineAvailablePropertiesARM.html)
