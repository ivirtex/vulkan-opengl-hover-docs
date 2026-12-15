[**VkVideoFormatQuantizationMapPropertiesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoFormatQuantizationMapPropertiesKHR.html) — Structure describing quantization map properties

When calling [vkGetPhysicalDeviceVideoFormatPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoFormatPropertiesKHR.html), the [VkVideoFormatQuantizationMapPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoFormatQuantizationMapPropertiesKHR.html) structure **can** be included in the `pNext` chain of the [VkVideoFormatPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoFormatPropertiesKHR.html) structure to retrieve video format properties specific to video encode quantization maps.

The `VkVideoFormatQuantizationMapPropertiesKHR` structure is defined as:

```c
// Provided by VK_KHR_video_encode_quantization_map
typedef struct VkVideoFormatQuantizationMapPropertiesKHR {
    VkStructureType sType;
    void* pNext;
    VkExtent2D quantizationMapTexelSize;
} VkVideoFormatQuantizationMapPropertiesKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `quantizationMapTexelSize` indicates the [quantization map texel size](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-quantization-map-texel-size) of the video format, i.e. the number of pixels corresponding to each quantization map texel.

## Description

The values returned in this structure are only defined if the allowed image usage flags returned in [VkVideoFormatPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoFormatPropertiesKHR.html)::`imageUsageFlags` for this video format include [VK\_IMAGE\_USAGE\_VIDEO\_ENCODE\_QUANTIZATION\_DELTA\_MAP\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) or [VK\_IMAGE\_USAGE\_VIDEO\_ENCODE\_EMPHASIS\_MAP\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html).

Implementations **may** support multiple quantization map texel sizes for a particular video format which is indicated by [vkGetPhysicalDeviceVideoFormatPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoFormatPropertiesKHR.html) returning multiple entries with different `quantizationMapTexelSize` values.

## See Also

[VK\_KHR\_video\_encode\_quantization\_map](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_quantization_map.html), [VkExtent2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent2D.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
