[**VkSamplerYcbcrRange**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrRange.html) — Range of encoded values in a color space

The [VkSamplerYcbcrRange](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrRange.html) enum describes whether color components are encoded using the full range of numerical values or whether values are reserved for headroom and foot room. [VkSamplerYcbcrRange](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrRange.html) is defined as:

```c
// Provided by VK_VERSION_1_1
typedef enum VkSamplerYcbcrRange {
    VK_SAMPLER_YCBCR_RANGE_ITU_FULL = 0,
    VK_SAMPLER_YCBCR_RANGE_ITU_NARROW = 1,
  // Provided by VK_KHR_sampler_ycbcr_conversion
    VK_SAMPLER_YCBCR_RANGE_ITU_FULL_KHR = VK_SAMPLER_YCBCR_RANGE_ITU_FULL,
  // Provided by VK_KHR_sampler_ycbcr_conversion
    VK_SAMPLER_YCBCR_RANGE_ITU_NARROW_KHR = VK_SAMPLER_YCBCR_RANGE_ITU_NARROW,
} VkSamplerYcbcrRange;
```

```c
// Provided by VK_KHR_sampler_ycbcr_conversion
// Equivalent to VkSamplerYcbcrRange
typedef VkSamplerYcbcrRange VkSamplerYcbcrRangeKHR;
```

## Description

- [VK\_SAMPLER\_YCBCR\_RANGE\_ITU\_FULL](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrRangeKHR.html) specifies that the full range of the encoded values are valid and interpreted according to the ITU “full range” quantization rules.
- [VK\_SAMPLER\_YCBCR\_RANGE\_ITU\_NARROW](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrRangeKHR.html) specifies that headroom and foot room are reserved in the numerical range of encoded values, and the remaining values are expanded according to the ITU “narrow range” quantization rules.

The formulae for these conversions are described in the [Sampler Y′CBCR Range Expansion](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-sampler-YCbCr-conversion-rangeexpand) section of the [Image Operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures) chapter.

No range modification takes place if `ycbcrModel` is [VK\_SAMPLER\_YCBCR\_MODEL\_CONVERSION\_RGB\_IDENTITY](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrModelConversionKHR.html); the `ycbcrRange` field of [VkSamplerYcbcrConversionCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionCreateInfo.html) is ignored in this case.

## See Also

[VK\_KHR\_sampler\_ycbcr\_conversion](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_sampler_ycbcr_conversion.html), [VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VkAndroidHardwareBufferFormatProperties2ANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkAndroidHardwareBufferFormatProperties2ANDROID.html), [VkAndroidHardwareBufferFormatPropertiesANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkAndroidHardwareBufferFormatPropertiesANDROID.html), [VkBufferCollectionPropertiesFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCollectionPropertiesFUCHSIA.html), [VkNativeBufferFormatPropertiesOHOS](https://docs.vulkan.org/refpages/latest/refpages/source/VkNativeBufferFormatPropertiesOHOS.html), [VkSamplerYcbcrConversionCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionCreateInfo.html), [VkScreenBufferFormatPropertiesQNX](https://docs.vulkan.org/refpages/latest/refpages/source/VkScreenBufferFormatPropertiesQNX.html)
