[**VkSamplerReductionMode**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerReductionMode.html) — Specify reduction mode for texture filtering

Reduction modes are specified by [VkSamplerReductionMode](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerReductionMode.html), which takes values:

```c
// Provided by VK_VERSION_1_2
typedef enum VkSamplerReductionMode {
    VK_SAMPLER_REDUCTION_MODE_WEIGHTED_AVERAGE = 0,
    VK_SAMPLER_REDUCTION_MODE_MIN = 1,
    VK_SAMPLER_REDUCTION_MODE_MAX = 2,
  // Provided by VK_QCOM_filter_cubic_clamp
    VK_SAMPLER_REDUCTION_MODE_WEIGHTED_AVERAGE_RANGECLAMP_QCOM = 1000521000,
  // Provided by VK_EXT_sampler_filter_minmax
    VK_SAMPLER_REDUCTION_MODE_WEIGHTED_AVERAGE_EXT = VK_SAMPLER_REDUCTION_MODE_WEIGHTED_AVERAGE,
  // Provided by VK_EXT_sampler_filter_minmax
    VK_SAMPLER_REDUCTION_MODE_MIN_EXT = VK_SAMPLER_REDUCTION_MODE_MIN,
  // Provided by VK_EXT_sampler_filter_minmax
    VK_SAMPLER_REDUCTION_MODE_MAX_EXT = VK_SAMPLER_REDUCTION_MODE_MAX,
} VkSamplerReductionMode;
```

```c
// Provided by VK_EXT_sampler_filter_minmax
// Equivalent to VkSamplerReductionMode
typedef VkSamplerReductionMode VkSamplerReductionModeEXT;
```

## Description

- [VK\_SAMPLER\_REDUCTION\_MODE\_WEIGHTED\_AVERAGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerReductionModeEXT.html) specifies that texel values are combined by computing a weighted average of values in the footprint, using weights as specified in [the image operations chapter](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-unnormalized-to-integer).
- [VK\_SAMPLER\_REDUCTION\_MODE\_MIN](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerReductionModeEXT.html) specifies that texel values are combined by taking the component-wise minimum of values in the footprint with non-zero weights.
- [VK\_SAMPLER\_REDUCTION\_MODE\_MAX](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerReductionModeEXT.html) specifies that texel values are combined by taking the component-wise maximum of values in the footprint with non-zero weights.
- [VK\_SAMPLER\_REDUCTION\_MODE\_WEIGHTED\_AVERAGE\_RANGECLAMP\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerReductionModeEXT.html) specifies that values are combined as described by [VK\_SAMPLER\_REDUCTION\_MODE\_WEIGHTED\_AVERAGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerReductionModeEXT.html), followed by a [texel range clamp](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-texel-range-clamp).

## See Also

[VK\_EXT\_sampler\_filter\_minmax](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_sampler_filter_minmax.html), [VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VkSamplerReductionModeCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerReductionModeCreateInfo.html)
