[**VkDataGraphOpticalFlowPerformanceLevelARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowPerformanceLevelARM.html) — Optical flow performance level types

Optical flow exposes performance levels which the user can choose based on the desired performance and quality requirement. The optical flow performance level types are defined with the following:

```c
// Provided by VK_ARM_data_graph_optical_flow
typedef enum VkDataGraphOpticalFlowPerformanceLevelARM {
    VK_DATA_GRAPH_OPTICAL_FLOW_PERFORMANCE_LEVEL_UNKNOWN_ARM = 0,
    VK_DATA_GRAPH_OPTICAL_FLOW_PERFORMANCE_LEVEL_SLOW_ARM = 1,
    VK_DATA_GRAPH_OPTICAL_FLOW_PERFORMANCE_LEVEL_MEDIUM_ARM = 2,
    VK_DATA_GRAPH_OPTICAL_FLOW_PERFORMANCE_LEVEL_FAST_ARM = 3,
} VkDataGraphOpticalFlowPerformanceLevelARM;
```

## Description

- [VK\_DATA\_GRAPH\_OPTICAL\_FLOW\_PERFORMANCE\_LEVEL\_SLOW\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowPerformanceLevelARM.html) is a level with slower performance but higher quality.
- [VK\_DATA\_GRAPH\_OPTICAL\_FLOW\_PERFORMANCE\_LEVEL\_MEDIUM\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowPerformanceLevelARM.html) is a level with medium performance and medium quality.
- [VK\_DATA\_GRAPH\_OPTICAL\_FLOW\_PERFORMANCE\_LEVEL\_FAST\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowPerformanceLevelARM.html) is a preset with higher performance but lower quality.

## See Also

[VK\_ARM\_data\_graph\_optical\_flow](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph_optical_flow.html), [VkDataGraphPipelineOpticalFlowCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineOpticalFlowCreateInfoARM.html)
