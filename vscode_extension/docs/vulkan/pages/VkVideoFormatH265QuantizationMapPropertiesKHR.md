[**VkVideoFormatH265QuantizationMapPropertiesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoFormatH265QuantizationMapPropertiesKHR.html) — Structure describing H.265 quantization map properties

When calling [vkGetPhysicalDeviceVideoFormatPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoFormatPropertiesKHR.html), the `VkVideoFormatH265QuantizationMapPropertiesKHR` structure **can** be included in the `pNext` chain of the [VkVideoFormatPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoFormatPropertiesKHR.html) structure to retrieve video format properties specific to video encode quantization maps used with an [H.265 encode profile](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h265-profile).

The `VkVideoFormatH265QuantizationMapPropertiesKHR` structure is defined as:

```c
// Provided by VK_KHR_video_encode_h265 with VK_KHR_video_encode_quantization_map
typedef struct VkVideoFormatH265QuantizationMapPropertiesKHR {
    VkStructureType sType;
    void* pNext;
    VkVideoEncodeH265CtbSizeFlagsKHR compatibleCtbSizes;
} VkVideoFormatH265QuantizationMapPropertiesKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `compatibleCtbSizes` is a bitmask of [VkVideoEncodeH265CtbSizeFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265CtbSizeFlagBitsKHR.html) indicating the CTB sizes that quantization maps using this video format are compatible with.

  > The value of `compatibleCtbSizes` does not limit the use of the specific quantization map format, but does limit the implementation in being able to encode pictures with CTB sizes not included in `compatibleCtbSizes` but otherwise supported by the used video profile, as indicated by [VkVideoEncodeH265CapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265CapabilitiesKHR.html)::`ctbSizes`. In particular, using smaller [quantization map texel sizes](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-quantization-map-texel-size) may prevent implementations from encoding with larger CTB sizes which may have a negative impact on the efficiency of the encoder.

## Description

The values returned in this structure are only defined if the allowed image usage flags returned in [VkVideoFormatPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoFormatPropertiesKHR.html)::`imageUsageFlags` for this video format include [VK\_IMAGE\_USAGE\_VIDEO\_ENCODE\_QUANTIZATION\_DELTA\_MAP\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) or [VK\_IMAGE\_USAGE\_VIDEO\_ENCODE\_EMPHASIS\_MAP\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html).

## See Also

[VK\_KHR\_video\_encode\_h265](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_h265.html), [VK\_KHR\_video\_encode\_quantization\_map](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_quantization_map.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkVideoEncodeH265CtbSizeFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265CtbSizeFlagsKHR.html)
