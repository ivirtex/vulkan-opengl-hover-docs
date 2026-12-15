[**VkSamplerYcbcrConversionCreateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionCreateInfo.html) — Structure specifying the parameters of the newly created conversion

The `VkSamplerYcbcrConversionCreateInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_1
typedef struct VkSamplerYcbcrConversionCreateInfo {
    VkStructureType sType;
    const void* pNext;
    VkFormat format;
    VkSamplerYcbcrModelConversion ycbcrModel;
    VkSamplerYcbcrRange ycbcrRange;
    VkComponentMapping components;
    VkChromaLocation xChromaOffset;
    VkChromaLocation yChromaOffset;
    VkFilter chromaFilter;
    VkBool32 forceExplicitReconstruction;
} VkSamplerYcbcrConversionCreateInfo;
```

```c
// Provided by VK_KHR_sampler_ycbcr_conversion
// Equivalent to VkSamplerYcbcrConversionCreateInfo
typedef VkSamplerYcbcrConversionCreateInfo VkSamplerYcbcrConversionCreateInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `format` is the format of the image from which color information will be retrieved.
- `ycbcrModel` describes the color matrix for conversion between color models.
- `ycbcrRange` describes whether the encoded values have headroom and foot room, or whether the encoding uses the full numerical range.
- `components` applies a *swizzle* based on [VkComponentSwizzle](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentSwizzle.html) enums prior to range expansion and color model conversion.
- `xChromaOffset` describes the [sample location](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-chroma-reconstruction) associated with downsampled chroma components in the x dimension. `xChromaOffset` has no effect for formats in which chroma components are not downsampled horizontally.
- `yChromaOffset` describes the [sample location](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-chroma-reconstruction) associated with downsampled chroma components in the y dimension. `yChromaOffset` has no effect for formats in which the chroma components are not downsampled vertically.
- `chromaFilter` is the filter for chroma reconstruction.
- `forceExplicitReconstruction` **can** be used to ensure that reconstruction is done explicitly, if supported.

## Description

> Setting `forceExplicitReconstruction` to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) **may** have a performance penalty on implementations where explicit reconstruction is not the default mode of operation.
>
> If `format` supports [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_YCBCR\_CONVERSION\_CHROMA\_RECONSTRUCTION\_EXPLICIT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) the `forceExplicitReconstruction` value behaves as if it were [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html).

If the `pNext` chain includes a [VkExternalFormatANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFormatANDROID.html) structure with non-zero `externalFormat` member, the sampler Y′CBCR conversion object represents an *external format conversion*, and `format` **must** be [VK\_FORMAT\_UNDEFINED](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html). Such conversions **must** only be used to sample image views with a matching [external format](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-external-android-hardware-buffer-external-formats). When creating an external format conversion, the value of `components` is ignored.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionCreateInfo.html#_description)

If `chromaFilter` is [VK\_FILTER\_NEAREST](https://docs.vulkan.org/refpages/latest/refpages/source/VkFilter.html), chroma samples are reconstructed to luma component resolution using nearest-neighbor sampling. Otherwise, chroma samples are reconstructed using interpolation. More details can be found in [the description of sampler Y′CBCR conversion](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-sampler-YCbCr-conversion) in the [Image Operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures) chapter.
