[**VkOpticalFlowSessionBindingPointNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionBindingPointNV.html) — Binding points of an optical flow session

The optical flow session binding points are defined with the following:

```c
// Provided by VK_NV_optical_flow
typedef enum VkOpticalFlowSessionBindingPointNV {
    VK_OPTICAL_FLOW_SESSION_BINDING_POINT_UNKNOWN_NV = 0,
    VK_OPTICAL_FLOW_SESSION_BINDING_POINT_INPUT_NV = 1,
    VK_OPTICAL_FLOW_SESSION_BINDING_POINT_REFERENCE_NV = 2,
    VK_OPTICAL_FLOW_SESSION_BINDING_POINT_HINT_NV = 3,
    VK_OPTICAL_FLOW_SESSION_BINDING_POINT_FLOW_VECTOR_NV = 4,
    VK_OPTICAL_FLOW_SESSION_BINDING_POINT_BACKWARD_FLOW_VECTOR_NV = 5,
    VK_OPTICAL_FLOW_SESSION_BINDING_POINT_COST_NV = 6,
    VK_OPTICAL_FLOW_SESSION_BINDING_POINT_BACKWARD_COST_NV = 7,
    VK_OPTICAL_FLOW_SESSION_BINDING_POINT_GLOBAL_FLOW_NV = 8,
} VkOpticalFlowSessionBindingPointNV;
```

## Description

- [VK\_OPTICAL\_FLOW\_SESSION\_BINDING\_POINT\_INPUT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionBindingPointNV.html) specifies the binding point for the input frame.
- [VK\_OPTICAL\_FLOW\_SESSION\_BINDING\_POINT\_REFERENCE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionBindingPointNV.html) specifies the binding point for the input reference frame.
- [VK\_OPTICAL\_FLOW\_SESSION\_BINDING\_POINT\_HINT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionBindingPointNV.html) specifies the binding point for the optional external hint flow vectors.
- [VK\_OPTICAL\_FLOW\_SESSION\_BINDING\_POINT\_FLOW\_VECTOR\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionBindingPointNV.html) specifies the binding point for output flow vectors of default forward flow calculation.
- [VK\_OPTICAL\_FLOW\_SESSION\_BINDING\_POINT\_BACKWARD\_FLOW\_VECTOR\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionBindingPointNV.html) specifies the binding point for the optional output flow vector map of optional backward flow calculation.
- [VK\_OPTICAL\_FLOW\_SESSION\_BINDING\_POINT\_COST\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionBindingPointNV.html) specifies the binding point for the optional output cost map of default forward flow calculation.
- [VK\_OPTICAL\_FLOW\_SESSION\_BINDING\_POINT\_BACKWARD\_COST\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionBindingPointNV.html) specifies the binding point for the optional output cost map of optional backward flow calculation.
- [VK\_OPTICAL\_FLOW\_SESSION\_BINDING\_POINT\_GLOBAL\_FLOW\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionBindingPointNV.html) specifies the binding point for the optional global flow value of default forward flow calculation.

## See Also

[VK\_NV\_optical\_flow](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_optical_flow.html), [vkBindOpticalFlowSessionImageNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkBindOpticalFlowSessionImageNV.html)
