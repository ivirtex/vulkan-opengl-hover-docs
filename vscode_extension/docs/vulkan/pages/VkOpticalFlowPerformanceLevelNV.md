[**VkOpticalFlowPerformanceLevelNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowPerformanceLevelNV.html) — Optical flow performance level types

Optical flow exposes performance levels which the application **can** choose based on the desired performance and quality requirement.

The optical flow performance level types are defined with the following:

```c
// Provided by VK_NV_optical_flow
typedef enum VkOpticalFlowPerformanceLevelNV {
    VK_OPTICAL_FLOW_PERFORMANCE_LEVEL_UNKNOWN_NV = 0,
    VK_OPTICAL_FLOW_PERFORMANCE_LEVEL_SLOW_NV = 1,
    VK_OPTICAL_FLOW_PERFORMANCE_LEVEL_MEDIUM_NV = 2,
    VK_OPTICAL_FLOW_PERFORMANCE_LEVEL_FAST_NV = 3,
} VkOpticalFlowPerformanceLevelNV;
```

## Description

- [VK\_OPTICAL\_FLOW\_PERFORMANCE\_LEVEL\_SLOW\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowPerformanceLevelNV.html) is a level with slower performance but higher quality.
- [VK\_OPTICAL\_FLOW\_PERFORMANCE\_LEVEL\_MEDIUM\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowPerformanceLevelNV.html) is a level with medium performance and medium quality.
- [VK\_OPTICAL\_FLOW\_PERFORMANCE\_LEVEL\_FAST\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowPerformanceLevelNV.html) is a preset with higher performance but lower quality.

## See Also

[VK\_NV\_optical\_flow](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_optical_flow.html), [VkOpticalFlowSessionCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionCreateInfoNV.html)
