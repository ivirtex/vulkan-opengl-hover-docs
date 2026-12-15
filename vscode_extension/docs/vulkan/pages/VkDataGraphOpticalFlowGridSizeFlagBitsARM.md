[**VkDataGraphOpticalFlowGridSizeFlagBitsARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowGridSizeFlagBitsARM.html) — Bits specifying grid sizes for optical flow operations

Optical flow vectors are generated block-wise, one vector for each block of NxN pixels (referred to as grid). Bits which **can** be set in [VkDataGraphPipelineOpticalFlowCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineOpticalFlowCreateInfoARM.html)::`outputGridSize` and [VkDataGraphPipelineOpticalFlowCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineOpticalFlowCreateInfoARM.html)::`hintGridSize`, or which are returned in [VkQueueFamilyDataGraphOpticalFlowPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyDataGraphOpticalFlowPropertiesARM.html)::`supportedOutputGridSizes` and [VkQueueFamilyDataGraphOpticalFlowPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyDataGraphOpticalFlowPropertiesARM.html)::`supportedHintGridSizes` controlling optical flow grid sizes, are:

```c
// Provided by VK_ARM_data_graph_optical_flow
typedef enum VkDataGraphOpticalFlowGridSizeFlagBitsARM {
    VK_DATA_GRAPH_OPTICAL_FLOW_GRID_SIZE_UNKNOWN_ARM = 0,
    VK_DATA_GRAPH_OPTICAL_FLOW_GRID_SIZE_1X1_BIT_ARM = 0x00000001,
    VK_DATA_GRAPH_OPTICAL_FLOW_GRID_SIZE_2X2_BIT_ARM = 0x00000002,
    VK_DATA_GRAPH_OPTICAL_FLOW_GRID_SIZE_4X4_BIT_ARM = 0x00000004,
    VK_DATA_GRAPH_OPTICAL_FLOW_GRID_SIZE_8X8_BIT_ARM = 0x00000008,
} VkDataGraphOpticalFlowGridSizeFlagBitsARM;
```

## Description

- [VK\_DATA\_GRAPH\_OPTICAL\_FLOW\_GRID\_SIZE\_1X1\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowGridSizeFlagBitsARM.html) specifies that grid is 1x1 pixel.
- [VK\_DATA\_GRAPH\_OPTICAL\_FLOW\_GRID\_SIZE\_2X2\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowGridSizeFlagBitsARM.html) specifies that grid is 2x2 pixel.
- [VK\_DATA\_GRAPH\_OPTICAL\_FLOW\_GRID\_SIZE\_4X4\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowGridSizeFlagBitsARM.html) specifies that grid is 4x4 pixel.
- [VK\_DATA\_GRAPH\_OPTICAL\_FLOW\_GRID\_SIZE\_8X8\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowGridSizeFlagBitsARM.html) specifies that grid is 8x8 pixel.

## See Also

[VK\_ARM\_data\_graph\_optical\_flow](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph_optical_flow.html), [VkDataGraphOpticalFlowGridSizeFlagsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowGridSizeFlagsARM.html)
