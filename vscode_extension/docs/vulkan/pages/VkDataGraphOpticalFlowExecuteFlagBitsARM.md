[**VkDataGraphOpticalFlowExecuteFlagBitsARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowExecuteFlagBitsARM.html) — Bits specifying flags for an optical flow vector calculation

Bits which **can** be set in [VkDataGraphPipelineOpticalFlowDispatchInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineOpticalFlowDispatchInfoARM.html)::`flags`, controlling optical flow execution, are:

```c
// Provided by VK_ARM_data_graph_optical_flow
typedef enum VkDataGraphOpticalFlowExecuteFlagBitsARM {
    VK_DATA_GRAPH_OPTICAL_FLOW_EXECUTE_DISABLE_TEMPORAL_HINTS_BIT_ARM = 0x00000001,
    VK_DATA_GRAPH_OPTICAL_FLOW_EXECUTE_INPUT_UNCHANGED_BIT_ARM = 0x00000002,
    VK_DATA_GRAPH_OPTICAL_FLOW_EXECUTE_REFERENCE_UNCHANGED_BIT_ARM = 0x00000004,
    VK_DATA_GRAPH_OPTICAL_FLOW_EXECUTE_INPUT_IS_PREVIOUS_REFERENCE_BIT_ARM = 0x00000008,
    VK_DATA_GRAPH_OPTICAL_FLOW_EXECUTE_REFERENCE_IS_PREVIOUS_INPUT_BIT_ARM = 0x00000010,
} VkDataGraphOpticalFlowExecuteFlagBitsARM;
```

## Description

- [VK\_DATA\_GRAPH\_OPTICAL\_FLOW\_EXECUTE\_DISABLE\_TEMPORAL\_HINTS\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowExecuteFlagBitsARM.html) specifies that temporal hints from previously generated flow vector map are not used. If temporal hints are enabled, the optical flow vector map from previous [vkCmdDispatchDataGraphARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchDataGraphARM.html) calls in the same graph pipeline session **may** be automatically used as hints for the current [vkCmdDispatchDataGraphARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchDataGraphARM.html) call, to take advantage of temporal correlation in a video sequence. Temporal hints should be disabled if there is a-priori knowledge of no temporal correlation (e.g. a scene change, independent successive image pairs).
- [VK\_DATA\_GRAPH\_OPTICAL\_FLOW\_EXECUTE\_INPUT\_UNCHANGED\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowExecuteFlagBitsARM.html) specifies that the contents of the input image are the same as in the previously executed [vkCmdDispatchDataGraphARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchDataGraphARM.html) call in the same graph pipeline session.
- [VK\_DATA\_GRAPH\_OPTICAL\_FLOW\_EXECUTE\_REFERENCE\_UNCHANGED\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowExecuteFlagBitsARM.html) specifies that the contents of the reference image are the same as in the previously executed [vkCmdDispatchDataGraphARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchDataGraphARM.html) call in the same graph pipeline session.
- [VK\_DATA\_GRAPH\_OPTICAL\_FLOW\_EXECUTE\_INPUT\_IS\_PREVIOUS\_REFERENCE\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowExecuteFlagBitsARM.html) specifies that the contents of the input image are the same as the contents of the reference image in the previously executed [vkCmdDispatchDataGraphARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchDataGraphARM.html) call in the same graph pipeline session.
- [VK\_DATA\_GRAPH\_OPTICAL\_FLOW\_EXECUTE\_REFERENCE\_IS\_PREVIOUS\_INPUT\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowExecuteFlagBitsARM.html) specifies that the contents of the reference image are the same as the contents of the input image in the previously executed [vkCmdDispatchDataGraphARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchDataGraphARM.html) call in the same graph pipeline session.

## See Also

[VK\_ARM\_data\_graph\_optical\_flow](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph_optical_flow.html), [VkDataGraphOpticalFlowExecuteFlagsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowExecuteFlagsARM.html)
