[**VkFragmentShadingRateNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkFragmentShadingRateNV.html) — Enumeration with fragment shading rates

If the [`fragmentShadingRateEnums`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-fragmentShadingRateEnums) feature is enabled, fragment shading rates may be specified using the [VkFragmentShadingRateNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkFragmentShadingRateNV.html) enumerated type defined as:

```c
// Provided by VK_NV_fragment_shading_rate_enums
typedef enum VkFragmentShadingRateNV {
    VK_FRAGMENT_SHADING_RATE_1_INVOCATION_PER_PIXEL_NV = 0,
    VK_FRAGMENT_SHADING_RATE_1_INVOCATION_PER_1X2_PIXELS_NV = 1,
    VK_FRAGMENT_SHADING_RATE_1_INVOCATION_PER_2X1_PIXELS_NV = 4,
    VK_FRAGMENT_SHADING_RATE_1_INVOCATION_PER_2X2_PIXELS_NV = 5,
    VK_FRAGMENT_SHADING_RATE_1_INVOCATION_PER_2X4_PIXELS_NV = 6,
    VK_FRAGMENT_SHADING_RATE_1_INVOCATION_PER_4X2_PIXELS_NV = 9,
    VK_FRAGMENT_SHADING_RATE_1_INVOCATION_PER_4X4_PIXELS_NV = 10,
    VK_FRAGMENT_SHADING_RATE_2_INVOCATIONS_PER_PIXEL_NV = 11,
    VK_FRAGMENT_SHADING_RATE_4_INVOCATIONS_PER_PIXEL_NV = 12,
    VK_FRAGMENT_SHADING_RATE_8_INVOCATIONS_PER_PIXEL_NV = 13,
    VK_FRAGMENT_SHADING_RATE_16_INVOCATIONS_PER_PIXEL_NV = 14,
    VK_FRAGMENT_SHADING_RATE_NO_INVOCATIONS_NV = 15,
} VkFragmentShadingRateNV;
```

## Description

- [VK\_FRAGMENT\_SHADING\_RATE\_1\_INVOCATION\_PER\_PIXEL\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkFragmentShadingRateNV.html) specifies a fragment size of 1x1 pixels.
- [VK\_FRAGMENT\_SHADING\_RATE\_1\_INVOCATION\_PER\_1X2\_PIXELS\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkFragmentShadingRateNV.html) specifies a fragment size of 1x2 pixels.
- [VK\_FRAGMENT\_SHADING\_RATE\_1\_INVOCATION\_PER\_2X1\_PIXELS\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkFragmentShadingRateNV.html) specifies a fragment size of 2x1 pixels.
- [VK\_FRAGMENT\_SHADING\_RATE\_1\_INVOCATION\_PER\_2X2\_PIXELS\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkFragmentShadingRateNV.html) specifies a fragment size of 2x2 pixels.
- [VK\_FRAGMENT\_SHADING\_RATE\_1\_INVOCATION\_PER\_2X4\_PIXELS\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkFragmentShadingRateNV.html) specifies a fragment size of 2x4 pixels.
- [VK\_FRAGMENT\_SHADING\_RATE\_1\_INVOCATION\_PER\_4X2\_PIXELS\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkFragmentShadingRateNV.html) specifies a fragment size of 4x2 pixels.
- [VK\_FRAGMENT\_SHADING\_RATE\_1\_INVOCATION\_PER\_4X4\_PIXELS\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkFragmentShadingRateNV.html) specifies a fragment size of 4x4 pixels.
- [VK\_FRAGMENT\_SHADING\_RATE\_2\_INVOCATIONS\_PER\_PIXEL\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkFragmentShadingRateNV.html) specifies a fragment size of 1x1 pixels, with two fragment shader invocations per fragment.
- [VK\_FRAGMENT\_SHADING\_RATE\_4\_INVOCATIONS\_PER\_PIXEL\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkFragmentShadingRateNV.html) specifies a fragment size of 1x1 pixels, with four fragment shader invocations per fragment.
- [VK\_FRAGMENT\_SHADING\_RATE\_8\_INVOCATIONS\_PER\_PIXEL\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkFragmentShadingRateNV.html) specifies a fragment size of 1x1 pixels, with eight fragment shader invocations per fragment.
- [VK\_FRAGMENT\_SHADING\_RATE\_16\_INVOCATIONS\_PER\_PIXEL\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkFragmentShadingRateNV.html) specifies a fragment size of 1x1 pixels, with sixteen fragment shader invocations per fragment.
- [VK\_FRAGMENT\_SHADING\_RATE\_NO\_INVOCATIONS\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkFragmentShadingRateNV.html) specifies that any portions of a primitive that use that shading rate should be discarded without invoking any fragment shader.

To use the shading rates [VK\_FRAGMENT\_SHADING\_RATE\_2\_INVOCATIONS\_PER\_PIXEL\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkFragmentShadingRateNV.html), [VK\_FRAGMENT\_SHADING\_RATE\_4\_INVOCATIONS\_PER\_PIXEL\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkFragmentShadingRateNV.html), [VK\_FRAGMENT\_SHADING\_RATE\_8\_INVOCATIONS\_PER\_PIXEL\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkFragmentShadingRateNV.html), and [VK\_FRAGMENT\_SHADING\_RATE\_16\_INVOCATIONS\_PER\_PIXEL\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkFragmentShadingRateNV.html) as a pipeline, primitive, or attachment shading rate, the [`supersampleFragmentShadingRates`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-supersampleFragmentShadingRates) feature **must** be enabled. To use the shading rate [VK\_FRAGMENT\_SHADING\_RATE\_NO\_INVOCATIONS\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkFragmentShadingRateNV.html) as a pipeline, primitive, or attachment shading rate, the [`noInvocationFragmentShadingRates`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-noInvocationFragmentShadingRates) feature **must** be enabled.

## See Also

[VK\_NV\_fragment\_shading\_rate\_enums](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_fragment_shading_rate_enums.html), [VkPipelineFragmentShadingRateEnumStateCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineFragmentShadingRateEnumStateCreateInfoNV.html), [vkCmdSetFragmentShadingRateEnumNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetFragmentShadingRateEnumNV.html)
