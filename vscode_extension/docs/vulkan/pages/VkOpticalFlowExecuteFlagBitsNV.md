[**VkOpticalFlowExecuteFlagBitsNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowExecuteFlagBitsNV.html) — Bits specifying flags for an optical flow vector calculation

Bits which **can** be set in [VkOpticalFlowExecuteInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowExecuteInfoNV.html)::`flags`, controlling optical flow execution, are:

```c
// Provided by VK_NV_optical_flow
typedef enum VkOpticalFlowExecuteFlagBitsNV {
    VK_OPTICAL_FLOW_EXECUTE_DISABLE_TEMPORAL_HINTS_BIT_NV = 0x00000001,
} VkOpticalFlowExecuteFlagBitsNV;
```

## Description

- [VK\_OPTICAL\_FLOW\_EXECUTE\_DISABLE\_TEMPORAL\_HINTS\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowExecuteFlagBitsNV.html) specifies that temporal hints from previously generated flow vectors are not used. If temporal hints are enabled, optical flow vectors from previous [vkCmdOpticalFlowExecuteNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdOpticalFlowExecuteNV.html) call are automatically used as hints for the current [vkCmdOpticalFlowExecuteNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdOpticalFlowExecuteNV.html) call, to take advantage of temporal correlation in a video sequence. Temporal hints should be disabled if there is a-priori knowledge of no temporal correlation (e.g. a scene change, independent successive frame pairs).

## See Also

[VK\_NV\_optical\_flow](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_optical_flow.html), [VkOpticalFlowExecuteFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowExecuteFlagsNV.html)
