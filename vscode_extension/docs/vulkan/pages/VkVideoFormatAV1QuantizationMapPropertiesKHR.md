[**VkVideoFormatAV1QuantizationMapPropertiesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoFormatAV1QuantizationMapPropertiesKHR.html) — Structure describing AV1 quantization map properties

When calling [vkGetPhysicalDeviceVideoFormatPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoFormatPropertiesKHR.html), the `VkVideoFormatAV1QuantizationMapPropertiesKHR` structure **can** be included in the `pNext` chain of the [VkVideoFormatPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoFormatPropertiesKHR.html) structure to retrieve video format properties specific to video encode quantization maps used with an [AV1 encode profile](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-profile).

The `VkVideoFormatAV1QuantizationMapPropertiesKHR` structure is defined as:

```c
// Provided by VK_KHR_video_encode_av1 with VK_KHR_video_encode_quantization_map
typedef struct VkVideoFormatAV1QuantizationMapPropertiesKHR {
    VkStructureType sType;
    void* pNext;
    VkVideoEncodeAV1SuperblockSizeFlagsKHR compatibleSuperblockSizes;
} VkVideoFormatAV1QuantizationMapPropertiesKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `compatibleSuperblockSizes` is a bitmask of [VkVideoEncodeAV1SuperblockSizeFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1SuperblockSizeFlagBitsKHR.html) indicating the AV1 superblock sizes that quantization maps using this video format are compatible with.

  > The value of `compatibleSuperblockSizes` does not limit the use of the specific quantization map format, but does limit the implementation in being able to encode pictures with superblock sizes not included in `compatibleSuperblockSizes` but otherwise supported by the used video profile, as indicated by [VkVideoEncodeAV1CapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1CapabilitiesKHR.html)::`superblockSizes`. In particular, using smaller [quantization map texel sizes](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-quantization-map-texel-size) may prevent implementations from encoding with larger superblock sizes which may have a negative impact on the efficiency of the encoder.

## Description

The values returned in this structure are only defined if the allowed image usage flags returned in [VkVideoFormatPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoFormatPropertiesKHR.html)::`imageUsageFlags` for this video format include [VK\_IMAGE\_USAGE\_VIDEO\_ENCODE\_QUANTIZATION\_DELTA\_MAP\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) or [VK\_IMAGE\_USAGE\_VIDEO\_ENCODE\_EMPHASIS\_MAP\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html).

## See Also

[VK\_KHR\_video\_encode\_av1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_av1.html), [VK\_KHR\_video\_encode\_quantization\_map](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_quantization_map.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkVideoEncodeAV1SuperblockSizeFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1SuperblockSizeFlagsKHR.html)
