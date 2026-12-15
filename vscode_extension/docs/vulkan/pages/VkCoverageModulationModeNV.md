[**VkCoverageModulationModeNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCoverageModulationModeNV.html) — Specify the coverage modulation mode

Possible values of [VkPipelineCoverageModulationStateCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCoverageModulationStateCreateInfoNV.html)::`coverageModulationMode`, specifying which color components are modulated, are:

```c
// Provided by VK_NV_framebuffer_mixed_samples
typedef enum VkCoverageModulationModeNV {
    VK_COVERAGE_MODULATION_MODE_NONE_NV = 0,
    VK_COVERAGE_MODULATION_MODE_RGB_NV = 1,
    VK_COVERAGE_MODULATION_MODE_ALPHA_NV = 2,
    VK_COVERAGE_MODULATION_MODE_RGBA_NV = 3,
} VkCoverageModulationModeNV;
```

## Description

- [VK\_COVERAGE\_MODULATION\_MODE\_NONE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCoverageModulationModeNV.html) specifies that no components are multiplied by the modulation factor.
- [VK\_COVERAGE\_MODULATION\_MODE\_RGB\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCoverageModulationModeNV.html) specifies that the red, green, and blue components are multiplied by the modulation factor.
- [VK\_COVERAGE\_MODULATION\_MODE\_ALPHA\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCoverageModulationModeNV.html) specifies that the alpha component is multiplied by the modulation factor.
- [VK\_COVERAGE\_MODULATION\_MODE\_RGBA\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCoverageModulationModeNV.html) specifies that all components are multiplied by the modulation factor.

## See Also

[VK\_NV\_framebuffer\_mixed\_samples](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_framebuffer_mixed_samples.html), [VkPipelineCoverageModulationStateCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCoverageModulationStateCreateInfoNV.html), [vkCmdSetCoverageModulationModeNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetCoverageModulationModeNV.html)
