[**VkFormatFeatureFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) — Bitmask specifying features supported by a buffer

Bits which **can** be set in the [VkFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatProperties.html) features `linearTilingFeatures`, `optimalTilingFeatures`, [VkDrmFormatModifierPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrmFormatModifierPropertiesEXT.html)::`drmFormatModifierTilingFeatures`, and `bufferFeatures` are:

> This functionality is superseded by [VkFormatFeatureFlagBits2](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#VkFormatFeatureFlagBits2). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-flagbits) for more information.

```c
// Provided by VK_VERSION_1_0
typedef enum VkFormatFeatureFlagBits {
    VK_FORMAT_FEATURE_SAMPLED_IMAGE_BIT = 0x00000001,
    VK_FORMAT_FEATURE_STORAGE_IMAGE_BIT = 0x00000002,
    VK_FORMAT_FEATURE_STORAGE_IMAGE_ATOMIC_BIT = 0x00000004,
    VK_FORMAT_FEATURE_UNIFORM_TEXEL_BUFFER_BIT = 0x00000008,
    VK_FORMAT_FEATURE_STORAGE_TEXEL_BUFFER_BIT = 0x00000010,
    VK_FORMAT_FEATURE_STORAGE_TEXEL_BUFFER_ATOMIC_BIT = 0x00000020,
    VK_FORMAT_FEATURE_VERTEX_BUFFER_BIT = 0x00000040,
    VK_FORMAT_FEATURE_COLOR_ATTACHMENT_BIT = 0x00000080,
    VK_FORMAT_FEATURE_COLOR_ATTACHMENT_BLEND_BIT = 0x00000100,
    VK_FORMAT_FEATURE_DEPTH_STENCIL_ATTACHMENT_BIT = 0x00000200,
    VK_FORMAT_FEATURE_BLIT_SRC_BIT = 0x00000400,
    VK_FORMAT_FEATURE_BLIT_DST_BIT = 0x00000800,
    VK_FORMAT_FEATURE_SAMPLED_IMAGE_FILTER_LINEAR_BIT = 0x00001000,
  // Provided by VK_VERSION_1_1
    VK_FORMAT_FEATURE_TRANSFER_SRC_BIT = 0x00004000,
  // Provided by VK_VERSION_1_1
    VK_FORMAT_FEATURE_TRANSFER_DST_BIT = 0x00008000,
  // Provided by VK_VERSION_1_1
    VK_FORMAT_FEATURE_MIDPOINT_CHROMA_SAMPLES_BIT = 0x00020000,
  // Provided by VK_VERSION_1_1
    VK_FORMAT_FEATURE_SAMPLED_IMAGE_YCBCR_CONVERSION_LINEAR_FILTER_BIT = 0x00040000,
  // Provided by VK_VERSION_1_1
    VK_FORMAT_FEATURE_SAMPLED_IMAGE_YCBCR_CONVERSION_SEPARATE_RECONSTRUCTION_FILTER_BIT = 0x00080000,
  // Provided by VK_VERSION_1_1
    VK_FORMAT_FEATURE_SAMPLED_IMAGE_YCBCR_CONVERSION_CHROMA_RECONSTRUCTION_EXPLICIT_BIT = 0x00100000,
  // Provided by VK_VERSION_1_1
    VK_FORMAT_FEATURE_SAMPLED_IMAGE_YCBCR_CONVERSION_CHROMA_RECONSTRUCTION_EXPLICIT_FORCEABLE_BIT = 0x00200000,
  // Provided by VK_VERSION_1_1
    VK_FORMAT_FEATURE_DISJOINT_BIT = 0x00400000,
  // Provided by VK_VERSION_1_1
    VK_FORMAT_FEATURE_COSITED_CHROMA_SAMPLES_BIT = 0x00800000,
  // Provided by VK_VERSION_1_2
    VK_FORMAT_FEATURE_SAMPLED_IMAGE_FILTER_MINMAX_BIT = 0x00010000,
  // Provided by VK_KHR_video_decode_queue
    VK_FORMAT_FEATURE_VIDEO_DECODE_OUTPUT_BIT_KHR = 0x02000000,
  // Provided by VK_KHR_video_decode_queue
    VK_FORMAT_FEATURE_VIDEO_DECODE_DPB_BIT_KHR = 0x04000000,
  // Provided by VK_KHR_acceleration_structure
    VK_FORMAT_FEATURE_ACCELERATION_STRUCTURE_VERTEX_BUFFER_BIT_KHR = 0x20000000,
  // Provided by VK_EXT_filter_cubic
    VK_FORMAT_FEATURE_SAMPLED_IMAGE_FILTER_CUBIC_BIT_EXT = 0x00002000,
  // Provided by VK_EXT_fragment_density_map
    VK_FORMAT_FEATURE_FRAGMENT_DENSITY_MAP_BIT_EXT = 0x01000000,
  // Provided by VK_KHR_fragment_shading_rate
    VK_FORMAT_FEATURE_FRAGMENT_SHADING_RATE_ATTACHMENT_BIT_KHR = 0x40000000,
  // Provided by VK_KHR_video_encode_queue
    VK_FORMAT_FEATURE_VIDEO_ENCODE_INPUT_BIT_KHR = 0x08000000,
  // Provided by VK_KHR_video_encode_queue
    VK_FORMAT_FEATURE_VIDEO_ENCODE_DPB_BIT_KHR = 0x10000000,
  // Provided by VK_IMG_filter_cubic
    VK_FORMAT_FEATURE_SAMPLED_IMAGE_FILTER_CUBIC_BIT_IMG = VK_FORMAT_FEATURE_SAMPLED_IMAGE_FILTER_CUBIC_BIT_EXT,
  // Provided by VK_KHR_maintenance1
    VK_FORMAT_FEATURE_TRANSFER_SRC_BIT_KHR = VK_FORMAT_FEATURE_TRANSFER_SRC_BIT,
  // Provided by VK_KHR_maintenance1
    VK_FORMAT_FEATURE_TRANSFER_DST_BIT_KHR = VK_FORMAT_FEATURE_TRANSFER_DST_BIT,
  // Provided by VK_EXT_sampler_filter_minmax
    VK_FORMAT_FEATURE_SAMPLED_IMAGE_FILTER_MINMAX_BIT_EXT = VK_FORMAT_FEATURE_SAMPLED_IMAGE_FILTER_MINMAX_BIT,
  // Provided by VK_KHR_sampler_ycbcr_conversion
    VK_FORMAT_FEATURE_MIDPOINT_CHROMA_SAMPLES_BIT_KHR = VK_FORMAT_FEATURE_MIDPOINT_CHROMA_SAMPLES_BIT,
  // Provided by VK_KHR_sampler_ycbcr_conversion
    VK_FORMAT_FEATURE_SAMPLED_IMAGE_YCBCR_CONVERSION_LINEAR_FILTER_BIT_KHR = VK_FORMAT_FEATURE_SAMPLED_IMAGE_YCBCR_CONVERSION_LINEAR_FILTER_BIT,
  // Provided by VK_KHR_sampler_ycbcr_conversion
    VK_FORMAT_FEATURE_SAMPLED_IMAGE_YCBCR_CONVERSION_SEPARATE_RECONSTRUCTION_FILTER_BIT_KHR = VK_FORMAT_FEATURE_SAMPLED_IMAGE_YCBCR_CONVERSION_SEPARATE_RECONSTRUCTION_FILTER_BIT,
  // Provided by VK_KHR_sampler_ycbcr_conversion
    VK_FORMAT_FEATURE_SAMPLED_IMAGE_YCBCR_CONVERSION_CHROMA_RECONSTRUCTION_EXPLICIT_BIT_KHR = VK_FORMAT_FEATURE_SAMPLED_IMAGE_YCBCR_CONVERSION_CHROMA_RECONSTRUCTION_EXPLICIT_BIT,
  // Provided by VK_KHR_sampler_ycbcr_conversion
    VK_FORMAT_FEATURE_SAMPLED_IMAGE_YCBCR_CONVERSION_CHROMA_RECONSTRUCTION_EXPLICIT_FORCEABLE_BIT_KHR = VK_FORMAT_FEATURE_SAMPLED_IMAGE_YCBCR_CONVERSION_CHROMA_RECONSTRUCTION_EXPLICIT_FORCEABLE_BIT,
  // Provided by VK_KHR_sampler_ycbcr_conversion
    VK_FORMAT_FEATURE_DISJOINT_BIT_KHR = VK_FORMAT_FEATURE_DISJOINT_BIT,
  // Provided by VK_KHR_sampler_ycbcr_conversion
    VK_FORMAT_FEATURE_COSITED_CHROMA_SAMPLES_BIT_KHR = VK_FORMAT_FEATURE_COSITED_CHROMA_SAMPLES_BIT,
} VkFormatFeatureFlagBits;
```

## Description

These values all have the same meaning as the equivalently named values for [VkFormatFeatureFlags2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlags2.html) and **may** be set in `linearTilingFeatures`, `optimalTilingFeatures`, and [VkDrmFormatModifierPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrmFormatModifierPropertiesEXT.html)::`drmFormatModifierTilingFeatures`, specifying that the features are supported by [images](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html) or [image views](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageView.html) or [sampler Y′CBCR conversion objects](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversion.html) created with the queried [vkGetPhysicalDeviceFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFormatProperties.html)::`format`:

- [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) specifies that an image view **can** be [sampled from](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-sampledimage).
- [VK\_FORMAT\_FEATURE\_STORAGE\_IMAGE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) specifies that an image view **can** be used as a [storage image](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-storageimage).
- [VK\_FORMAT\_FEATURE\_STORAGE\_IMAGE\_ATOMIC\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) specifies that an image view **can** be used as a storage image that supports atomic operations.
- [VK\_FORMAT\_FEATURE\_COLOR\_ATTACHMENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) specifies that an image view **can** be used as a framebuffer color attachment and as an input attachment.
- [VK\_FORMAT\_FEATURE\_COLOR\_ATTACHMENT\_BLEND\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) specifies that an image view **can** be used as a framebuffer color attachment that supports blending.
- [VK\_FORMAT\_FEATURE\_DEPTH\_STENCIL\_ATTACHMENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) specifies that an image view **can** be used as a framebuffer depth/stencil attachment and as an input attachment.
- [VK\_FORMAT\_FEATURE\_BLIT\_SRC\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) specifies that an image **can** be used as `srcImage` for the `vkCmdBlitImage2` and `vkCmdBlitImage` commands.
- [VK\_FORMAT\_FEATURE\_BLIT\_DST\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) specifies that an image **can** be used as `dstImage` for the `vkCmdBlitImage2` and `vkCmdBlitImage` commands.
- [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_FILTER\_LINEAR\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) specifies that if [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) is also set, an image view **can** be used with a sampler that has either of `magFilter` or `minFilter` set to [VK\_FILTER\_LINEAR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFilter.html), or `mipmapMode` set to [VK\_SAMPLER\_MIPMAP\_MODE\_LINEAR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerMipmapMode.html). If [VK\_FORMAT\_FEATURE\_BLIT\_SRC\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) is also set, an image can be used as the `srcImage` to `vkCmdBlitImage2` and `vkCmdBlitImage` with a `filter` of [VK\_FILTER\_LINEAR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFilter.html). This bit **must** only be exposed for formats that also support the [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) or [VK\_FORMAT\_FEATURE\_BLIT\_SRC\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html).

  If the format being queried is a depth/stencil format, this bit only specifies that the depth aspect (not the stencil aspect) of an image of this format supports linear filtering, and that linear filtering of the depth aspect is supported whether depth compare is enabled in the sampler or not. Where depth comparison is supported it **may** be linear filtered whether this bit is present or not, but where this bit is not present the filtered value **may** be computed in an implementation-dependent manner which differs from the normal rules of linear filtering. The resulting value **must** be in the range \[0,1] and **should** be proportional to, or a weighted average of, the number of comparison passes or failures.
- [VK\_FORMAT\_FEATURE\_TRANSFER\_SRC\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) specifies that an image **can** be used as a source image for [copy commands](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#copies). If the application `apiVersion` is Vulkan 1.0 and `VK_KHR_maintenance1` is not supported, [VK\_FORMAT\_FEATURE\_TRANSFER\_SRC\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) is implied to be set when the format feature flag is not 0.
- [VK\_FORMAT\_FEATURE\_TRANSFER\_DST\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) specifies that an image **can** be used as a destination image for [copy commands](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#copies) and [clear commands](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#clears). If the application `apiVersion` is Vulkan 1.0 and `VK_KHR_maintenance1` is not supported, [VK\_FORMAT\_FEATURE\_TRANSFER\_DST\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) is implied to be set when the format feature flag is not 0.
- [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_FILTER\_MINMAX\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) specifies that `VkImage` **can** be used as a sampled image with a min or max [VkSamplerReductionMode](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerReductionMode.html). This bit **must** only be exposed for formats that also support the [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html).
- [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_FILTER\_CUBIC\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) specifies that `VkImage` **can** be used with a sampler that has either of `magFilter` or `minFilter` set to [VK\_FILTER\_CUBIC\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFilter.html), or be the source image for a blit with `filter` set to [VK\_FILTER\_CUBIC\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFilter.html). This bit **must** only be exposed for formats that also support the [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html). If the format being queried is a depth/stencil format, this only specifies that the depth aspect is cubic filterable.
- [VK\_FORMAT\_FEATURE\_MIDPOINT\_CHROMA\_SAMPLES\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) specifies that an application **can** define a [sampler Y′CBCR conversion](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#samplers-YCbCr-conversion) using this format as a source, and that an image of this format **can** be used with a [VkSamplerYcbcrConversionCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionCreateInfo.html) `xChromaOffset` and/or `yChromaOffset` of [VK\_CHROMA\_LOCATION\_MIDPOINT](https://docs.vulkan.org/refpages/latest/refpages/source/VkChromaLocationKHR.html). Otherwise both `xChromaOffset` and `yChromaOffset` **must** be [VK\_CHROMA\_LOCATION\_COSITED\_EVEN](https://docs.vulkan.org/refpages/latest/refpages/source/VkChromaLocationKHR.html). If a format does not incorporate chroma downsampling (it is not a “422” or “420” format) but the implementation supports sampler Y′CBCR conversion for this format, the implementation **must** set [VK\_FORMAT\_FEATURE\_MIDPOINT\_CHROMA\_SAMPLES\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html).
- [VK\_FORMAT\_FEATURE\_COSITED\_CHROMA\_SAMPLES\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) specifies that an application **can** define a [sampler Y′CBCR conversion](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#samplers-YCbCr-conversion) using this format as a source, and that an image of this format **can** be used with a [VkSamplerYcbcrConversionCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionCreateInfo.html) `xChromaOffset` and/or `yChromaOffset` of [VK\_CHROMA\_LOCATION\_COSITED\_EVEN](https://docs.vulkan.org/refpages/latest/refpages/source/VkChromaLocationKHR.html). Otherwise both `xChromaOffset` and `yChromaOffset` **must** be [VK\_CHROMA\_LOCATION\_MIDPOINT](https://docs.vulkan.org/refpages/latest/refpages/source/VkChromaLocationKHR.html). If neither [VK\_FORMAT\_FEATURE\_COSITED\_CHROMA\_SAMPLES\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) nor [VK\_FORMAT\_FEATURE\_MIDPOINT\_CHROMA\_SAMPLES\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) is set, the application **must** not define a [sampler Y′CBCR conversion](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#samplers-YCbCr-conversion) using this format as a source.
- [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_YCBCR\_CONVERSION\_LINEAR\_FILTER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) specifies that an application **can** define a [sampler Y′CBCR conversion](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#samplers-YCbCr-conversion) using this format as a source with `chromaFilter` set to [VK\_FILTER\_LINEAR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFilter.html).
- [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_YCBCR\_CONVERSION\_SEPARATE\_RECONSTRUCTION\_FILTER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) specifies that the format can have different chroma, min, and mag filters.
- [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_YCBCR\_CONVERSION\_CHROMA\_RECONSTRUCTION\_EXPLICIT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) specifies that reconstruction is explicit, as described in [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-chroma-reconstruction](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-chroma-reconstruction). If this bit is not present, reconstruction is implicit by default.
- [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_YCBCR\_CONVERSION\_CHROMA\_RECONSTRUCTION\_EXPLICIT\_FORCEABLE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) specifies that reconstruction **can** be forcibly made explicit by setting [VkSamplerYcbcrConversionCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionCreateInfo.html)::`forceExplicitReconstruction` to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html). If the format being queried supports [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_YCBCR\_CONVERSION\_CHROMA\_RECONSTRUCTION\_EXPLICIT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) it **must** also support [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_YCBCR\_CONVERSION\_CHROMA\_RECONSTRUCTION\_EXPLICIT\_FORCEABLE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html).
- [VK\_FORMAT\_FEATURE\_DISJOINT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) specifies that a multi-planar image **can** have the [VK\_IMAGE\_CREATE\_DISJOINT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) set during image creation. An implementation **must** not set [VK\_FORMAT\_FEATURE\_DISJOINT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) for *single-plane formats*.
- [VK\_FORMAT\_FEATURE\_FRAGMENT\_DENSITY\_MAP\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) specifies that an image view **can** be used as a [fragment density map attachment](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-fragmentdensitymapattachment).
- [VK\_FORMAT\_FEATURE\_FRAGMENT\_SHADING\_RATE\_ATTACHMENT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) specifies that an image view **can** be used as a [fragment shading rate attachment](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-fragment-shading-rate-attachment). An implementation **must** not set this feature for formats with a [numeric format](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-numericformat) other than `UINT`, or set it as a buffer feature.
- [VK\_FORMAT\_FEATURE\_VIDEO\_DECODE\_OUTPUT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) specifies that an image view with this format **can** be used as a [decode output picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#decode-output-picture) in [video decode operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-decode-operations).
- [VK\_FORMAT\_FEATURE\_VIDEO\_DECODE\_DPB\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) specifies that an image view with this format **can** be used as an output [reconstructed picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#reconstructed-picture) or an input [reference picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#reference-picture) in [video decode operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-decode-operations).
- [VK\_FORMAT\_FEATURE\_VIDEO\_ENCODE\_INPUT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) specifies that an image view with this format **can** be used as an [encode input picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-input-picture) or as a [downsampled picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-downsampled-picture) in [video encode operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-encode-operations).
- [VK\_FORMAT\_FEATURE\_VIDEO\_ENCODE\_DPB\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) specifies that an image view with this format **can** be used as an output [reconstructed picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#reconstructed-picture) or an input [reference picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#reference-picture) in [video encode operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-encode-operations).

  > Specific [video profiles](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-profiles) **may** have additional restrictions on the format and other image creation parameters corresponding to image views used by video coding operations that **can** be enumerated using the [vkGetPhysicalDeviceVideoFormatPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoFormatPropertiesKHR.html) command.

The following bits **may** be set in `bufferFeatures`, specifying that the features are supported by [buffers](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html) or [buffer views](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferView.html) created with the queried [vkGetPhysicalDeviceFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFormatProperties.html)::`format`:

- [VK\_FORMAT\_FEATURE\_UNIFORM\_TEXEL\_BUFFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) specifies that the format **can** be used to create a buffer view that **can** be bound to a [VK\_DESCRIPTOR\_TYPE\_UNIFORM\_TEXEL\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) descriptor.
- [VK\_FORMAT\_FEATURE\_STORAGE\_TEXEL\_BUFFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) specifies that the format **can** be used to create a buffer view that **can** be bound to a [VK\_DESCRIPTOR\_TYPE\_STORAGE\_TEXEL\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) descriptor.
- [VK\_FORMAT\_FEATURE\_STORAGE\_TEXEL\_BUFFER\_ATOMIC\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) specifies that atomic operations are supported on [VK\_DESCRIPTOR\_TYPE\_STORAGE\_TEXEL\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) with this format.
- [VK\_FORMAT\_FEATURE\_VERTEX\_BUFFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) specifies that the format **can** be used as a vertex attribute format (`VkVertexInputAttributeDescription`::`format`).
- [VK\_FORMAT\_FEATURE\_ACCELERATION\_STRUCTURE\_VERTEX\_BUFFER\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) specifies that the format **can** be used as the vertex format when creating an [acceleration structure](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#acceleration-structure) (`VkAccelerationStructureGeometryTrianglesDataKHR`::`vertexFormat`). This format **can** also be used as the vertex format in host memory when doing [host acceleration structure](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#host-acceleration-structure) builds.

> [VK\_FORMAT\_FEATURE\_STORAGE\_IMAGE\_ATOMIC\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) and [VK\_FORMAT\_FEATURE\_STORAGE\_TEXEL\_BUFFER\_ATOMIC\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) are only intended to be advertised for single-component formats, since SPIR-V atomic operations require a scalar type.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkFormatFeatureFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlags.html)
