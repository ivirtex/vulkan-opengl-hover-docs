[**VkDataGraphOpticalFlowImageUsageFlagBitsARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowImageUsageFlagBitsARM.html) — Bits specifying image usage for optical flow operations

Bits which **can** be set in [VkDataGraphOpticalFlowImageFormatInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowImageFormatInfoARM.html)::`usage`, controlling optical flow usage, are:

```c
// Provided by VK_ARM_data_graph_optical_flow
typedef enum VkDataGraphOpticalFlowImageUsageFlagBitsARM {
    VK_DATA_GRAPH_OPTICAL_FLOW_IMAGE_USAGE_UNKNOWN_ARM = 0,
    VK_DATA_GRAPH_OPTICAL_FLOW_IMAGE_USAGE_INPUT_BIT_ARM = 0x00000001,
    VK_DATA_GRAPH_OPTICAL_FLOW_IMAGE_USAGE_OUTPUT_BIT_ARM = 0x00000002,
    VK_DATA_GRAPH_OPTICAL_FLOW_IMAGE_USAGE_HINT_BIT_ARM = 0x00000004,
    VK_DATA_GRAPH_OPTICAL_FLOW_IMAGE_USAGE_COST_BIT_ARM = 0x00000008,
} VkDataGraphOpticalFlowImageUsageFlagBitsARM;
```

## Description

- [VK\_DATA\_GRAPH\_OPTICAL\_FLOW\_IMAGE\_USAGE\_INPUT\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowImageUsageFlagBitsARM.html) specifies that the image **can** be used as input or reference image for an optical flow operation.
- [VK\_DATA\_GRAPH\_OPTICAL\_FLOW\_IMAGE\_USAGE\_OUTPUT\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowImageUsageFlagBitsARM.html) specifies that the image **can** be used as output flow vector map for an optical flow operation.
- [VK\_DATA\_GRAPH\_OPTICAL\_FLOW\_IMAGE\_USAGE\_HINT\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowImageUsageFlagBitsARM.html) specifies that the image **can** be used as hint flow vector map for an optical flow operation.
- [VK\_DATA\_GRAPH\_OPTICAL\_FLOW\_IMAGE\_USAGE\_COST\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowImageUsageFlagBitsARM.html) specifies that the image **can** be used as output cost map for an optical flow operation.

## See Also

[VK\_ARM\_data\_graph\_optical\_flow](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph_optical_flow.html), [VkDataGraphOpticalFlowImageUsageFlagsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowImageUsageFlagsARM.html)
