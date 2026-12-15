[**VkOpticalFlowSessionCreateFlagBitsNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionCreateFlagBitsNV.html) — Bits specifying flags for optical flow session

Bits which **can** be set in [VkOpticalFlowSessionCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionCreateInfoNV.html)::`flags`, controlling optical flow session operations, are:

```c
// Provided by VK_NV_optical_flow
typedef enum VkOpticalFlowSessionCreateFlagBitsNV {
    VK_OPTICAL_FLOW_SESSION_CREATE_ENABLE_HINT_BIT_NV = 0x00000001,
    VK_OPTICAL_FLOW_SESSION_CREATE_ENABLE_COST_BIT_NV = 0x00000002,
    VK_OPTICAL_FLOW_SESSION_CREATE_ENABLE_GLOBAL_FLOW_BIT_NV = 0x00000004,
    VK_OPTICAL_FLOW_SESSION_CREATE_ALLOW_REGIONS_BIT_NV = 0x00000008,
    VK_OPTICAL_FLOW_SESSION_CREATE_BOTH_DIRECTIONS_BIT_NV = 0x00000010,
} VkOpticalFlowSessionCreateFlagBitsNV;
```

## Description

- [VK\_OPTICAL\_FLOW\_SESSION\_CREATE\_ENABLE\_HINT\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionCreateFlagBitsNV.html) specifies that a [VkImageView](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageView.html) with external flow vectors will be used as hints in performing the motion search and **must** be bound to [VK\_OPTICAL\_FLOW\_SESSION\_BINDING\_POINT\_HINT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionBindingPointNV.html).
- [VK\_OPTICAL\_FLOW\_SESSION\_CREATE\_ENABLE\_COST\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionCreateFlagBitsNV.html) specifies that the cost for the forward flow is generated in a [VkImageView](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageView.html) which **must** be bound to [VK\_OPTICAL\_FLOW\_SESSION\_BINDING\_POINT\_COST\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionBindingPointNV.html). Additionally, if [VK\_OPTICAL\_FLOW\_SESSION\_CREATE\_BOTH\_DIRECTIONS\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionCreateFlagBitsNV.html) is also set, the cost for backward flow is generated in a [VkImageView](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageView.html) which **must** be bound to [VK\_OPTICAL\_FLOW\_SESSION\_BINDING\_POINT\_BACKWARD\_COST\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionBindingPointNV.html). The cost is the confidence level of the flow vector for each grid in the frame. The cost implies how (in)accurate the flow vector is. Higher cost value implies the flow vector to be less accurate and vice-versa.
- [VK\_OPTICAL\_FLOW\_SESSION\_CREATE\_ENABLE\_GLOBAL\_FLOW\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionCreateFlagBitsNV.html) specifies that a global flow vector is estimated from forward flow in a single pixel [VkImageView](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageView.html) which **must** be bound to [VK\_OPTICAL\_FLOW\_SESSION\_BINDING\_POINT\_GLOBAL\_FLOW\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionBindingPointNV.html).
- [VK\_OPTICAL\_FLOW\_SESSION\_CREATE\_ALLOW\_REGIONS\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionCreateFlagBitsNV.html) specifies that regions of interest **can** be specified in [VkOpticalFlowExecuteInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowExecuteInfoNV.html).
- [VK\_OPTICAL\_FLOW\_SESSION\_CREATE\_BOTH\_DIRECTIONS\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionCreateFlagBitsNV.html) specifies that backward flow is generated in addition to forward flow which is always generated.

## See Also

[VK\_NV\_optical\_flow](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_optical_flow.html), [VkOpticalFlowSessionCreateFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionCreateFlagsNV.html)
