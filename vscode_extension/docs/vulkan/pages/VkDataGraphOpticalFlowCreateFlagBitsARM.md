[**VkDataGraphOpticalFlowCreateFlagBitsARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowCreateFlagBitsARM.html) — Bits specifying flags for newly created optical flow data graph node

Bits which **can** be set in [VkDataGraphPipelineOpticalFlowCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineOpticalFlowCreateInfoARM.html)::`flags`, controlling optical flow pipeline operations, are:

```c
// Provided by VK_ARM_data_graph_optical_flow
typedef enum VkDataGraphOpticalFlowCreateFlagBitsARM {
    VK_DATA_GRAPH_OPTICAL_FLOW_CREATE_ENABLE_HINT_BIT_ARM = 0x00000001,
    VK_DATA_GRAPH_OPTICAL_FLOW_CREATE_ENABLE_COST_BIT_ARM = 0x00000002,
    VK_DATA_GRAPH_OPTICAL_FLOW_CREATE_RESERVED_30_BIT_ARM = 0x40000000,
} VkDataGraphOpticalFlowCreateFlagBitsARM;
```

## Description

- [VK\_DATA\_GRAPH\_OPTICAL\_FLOW\_CREATE\_ENABLE\_HINT\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowCreateFlagBitsARM.html) specifies that a [VkImageView](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageView.html) with external flow vector map will be used as hints in performing the motion search and **must** be connected to [VK\_DATA\_GRAPH\_PIPELINE\_NODE\_CONNECTION\_TYPE\_OPTICAL\_FLOW\_HINT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineNodeConnectionTypeARM.html).
- [VK\_DATA\_GRAPH\_OPTICAL\_FLOW\_CREATE\_ENABLE\_COST\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowCreateFlagBitsARM.html) specifies that the cost for the forward flow is generated in a [VkImageView](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageView.html) which **must** be connected to [VK\_DATA\_GRAPH\_PIPELINE\_NODE\_CONNECTION\_TYPE\_OPTICAL\_FLOW\_COST\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineNodeConnectionTypeARM.html). The cost is the confidence level of the flow vector for each grid in the image. The cost implies how (in)accurate the flow vector is. Higher cost value implies the flow vector to be less accurate and vice-versa.

## See Also

[VK\_ARM\_data\_graph\_optical\_flow](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph_optical_flow.html), [VkDataGraphOpticalFlowCreateFlagsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowCreateFlagsARM.html)
