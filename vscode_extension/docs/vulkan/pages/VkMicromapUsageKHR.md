[**VkMicromapUsageKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapUsageKHR.html) — Structure specifying the usage information used to build a micromap

The `VkMicromapUsageKHR` structure is defined as:

```c
// Provided by VK_KHR_opacity_micromap
typedef struct VkMicromapUsageKHR {
    uint32_t count;
    uint32_t subdivisionLevel;
    VkOpacityMicromapFormatKHR format;
} VkMicromapUsageKHR;
```

## Members

- `count` is the number of triangles in the usage format defined by the `subdivisionLevel` and `format` below in the micromap
- `subdivisionLevel` is the subdivision level of this usage format
- `format` is the format of this usage format

## Description

The `format` is interpreted based on the `type` of the micromap using it.

## See Also

[VK\_KHR\_opacity\_micromap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_opacity_micromap.html), [VkAccelerationStructureGeometryMicromapDataKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryMicromapDataKHR.html), [VkOpacityMicromapFormatKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpacityMicromapFormatKHR.html)
