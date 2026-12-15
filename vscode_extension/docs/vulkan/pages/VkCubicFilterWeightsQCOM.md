[**VkCubicFilterWeightsQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCubicFilterWeightsQCOM.html) — Specify cubic weights for texture filtering

Possible values of the [VkSamplerCubicWeightsCreateInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCubicWeightsCreateInfoQCOM.html)::`cubicWeights`, specifying cubic weights used in [Texel Cubic Filtering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-texel-cubic-filtering) are:

```c
// Provided by VK_QCOM_filter_cubic_weights
typedef enum VkCubicFilterWeightsQCOM {
    VK_CUBIC_FILTER_WEIGHTS_CATMULL_ROM_QCOM = 0,
    VK_CUBIC_FILTER_WEIGHTS_ZERO_TANGENT_CARDINAL_QCOM = 1,
    VK_CUBIC_FILTER_WEIGHTS_B_SPLINE_QCOM = 2,
    VK_CUBIC_FILTER_WEIGHTS_MITCHELL_NETRAVALI_QCOM = 3,
} VkCubicFilterWeightsQCOM;
```

## Description

- [VK\_CUBIC\_FILTER\_WEIGHTS\_CATMULL\_ROM\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkCubicFilterWeightsQCOM.html) specifies Catmull-Rom weights.
- [VK\_CUBIC\_FILTER\_WEIGHTS\_ZERO\_TANGENT\_CARDINAL\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkCubicFilterWeightsQCOM.html) specifies Zero Tangent Cardinal weights.
- [VK\_CUBIC\_FILTER\_WEIGHTS\_B\_SPLINE\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkCubicFilterWeightsQCOM.html) specifies B-Spline weights.
- [VK\_CUBIC\_FILTER\_WEIGHTS\_MITCHELL\_NETRAVALI\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkCubicFilterWeightsQCOM.html) specifies Mitchell-Netravali weights.

## See Also

[VK\_QCOM\_filter\_cubic\_weights](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_filter_cubic_weights.html), [VkBlitImageCubicWeightsInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlitImageCubicWeightsInfoQCOM.html), [VkSamplerCubicWeightsCreateInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCubicWeightsCreateInfoQCOM.html)
