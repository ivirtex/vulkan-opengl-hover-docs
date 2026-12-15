[**VkOpticalFlowGridSizeFlagBitsNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowGridSizeFlagBitsNV.html) — Bits specifying grid sizes for optical flow operations

Optical flow vectors are generated block-wise, one vector for each block of NxN pixels (referred to as grid).

Bits which **can** be set in [VkOpticalFlowSessionCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionCreateInfoNV.html)::`outputGridSize` and [VkOpticalFlowSessionCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionCreateInfoNV.html)::`hintGridSize`, or which are returned in [VkPhysicalDeviceOpticalFlowPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceOpticalFlowPropertiesNV.html)::`supportedOutputGridSizes` and [VkPhysicalDeviceOpticalFlowPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceOpticalFlowPropertiesNV.html)::`supportedHintGridSizes` controlling optical flow grid sizes, are:

```c
// Provided by VK_NV_optical_flow
typedef enum VkOpticalFlowGridSizeFlagBitsNV {
    VK_OPTICAL_FLOW_GRID_SIZE_UNKNOWN_NV = 0,
    VK_OPTICAL_FLOW_GRID_SIZE_1X1_BIT_NV = 0x00000001,
    VK_OPTICAL_FLOW_GRID_SIZE_2X2_BIT_NV = 0x00000002,
    VK_OPTICAL_FLOW_GRID_SIZE_4X4_BIT_NV = 0x00000004,
    VK_OPTICAL_FLOW_GRID_SIZE_8X8_BIT_NV = 0x00000008,
} VkOpticalFlowGridSizeFlagBitsNV;
```

## Description

- [VK\_OPTICAL\_FLOW\_GRID\_SIZE\_1X1\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowGridSizeFlagBitsNV.html) specifies that grid is 1x1 pixel.
- [VK\_OPTICAL\_FLOW\_GRID\_SIZE\_2X2\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowGridSizeFlagBitsNV.html) specifies that grid is 2x2 pixel.
- [VK\_OPTICAL\_FLOW\_GRID\_SIZE\_4X4\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowGridSizeFlagBitsNV.html) specifies that grid is 4x4 pixel.
- [VK\_OPTICAL\_FLOW\_GRID\_SIZE\_8X8\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowGridSizeFlagBitsNV.html) specifies that grid is 8x8 pixel.

## See Also

[VK\_NV\_optical\_flow](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_optical_flow.html), [VkOpticalFlowGridSizeFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowGridSizeFlagsNV.html)
