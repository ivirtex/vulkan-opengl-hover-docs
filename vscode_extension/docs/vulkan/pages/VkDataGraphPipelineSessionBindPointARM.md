[**VkDataGraphPipelineSessionBindPointARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionBindPointARM.html) — Enumeration describing the bind points of a data graph pipeline session

Possible values of [VkDataGraphPipelineSessionBindPointARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionBindPointARM.html), specifying the bind point of a data graph pipeline session, are:

```c
// Provided by VK_ARM_data_graph
typedef enum VkDataGraphPipelineSessionBindPointARM {
    VK_DATA_GRAPH_PIPELINE_SESSION_BIND_POINT_TRANSIENT_ARM = 0,
  // Provided by VK_ARM_data_graph_optical_flow
    VK_DATA_GRAPH_PIPELINE_SESSION_BIND_POINT_OPTICAL_FLOW_CACHE_ARM = 1000631001,
  // Provided by VK_ARM_data_graph_neural_accelerator_statistics
    VK_DATA_GRAPH_PIPELINE_SESSION_BIND_POINT_NEURAL_ACCELERATOR_STATISTICS_ARM = 1000676000,
} VkDataGraphPipelineSessionBindPointARM;
```

## Description

- [VK\_DATA\_GRAPH\_PIPELINE\_SESSION\_BIND\_POINT\_TRANSIENT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionBindPointARM.html) corresponds to the transient data produced and consumed during one dispatch of a data graph pipeline in a data graph pipeline session. This transient data is never reused by subsequent dispatches and can safely be clobbered once a [vkCmdDispatchDataGraphARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchDataGraphARM.html) command completes execution.
- [VK\_DATA\_GRAPH\_PIPELINE\_SESSION\_BIND\_POINT\_OPTICAL\_FLOW\_CACHE\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionBindPointARM.html) corresponds to the cache for [optical flow operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#graphs-operations-opticalflow).
- [VK\_DATA\_GRAPH\_PIPELINE\_SESSION\_BIND\_POINT\_NEURAL\_ACCELERATOR\_STATISTICS\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionBindPointARM.html) corresponds to neural statistics data produced during one dispatch of a data graph pipeline in a data graph pipeline session.

## See Also

[VK\_ARM\_data\_graph](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph.html), [VkBindDataGraphPipelineSessionMemoryInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindDataGraphPipelineSessionMemoryInfoARM.html), [VkDataGraphPipelineSessionBindPointRequirementARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionBindPointRequirementARM.html), [VkDataGraphPipelineSessionMemoryRequirementsInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionMemoryRequirementsInfoARM.html)
