[**VkConservativeRasterizationModeEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkConservativeRasterizationModeEXT.html) — Specify the conservative rasterization mode

Possible values of [VkPipelineRasterizationConservativeStateCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationConservativeStateCreateInfoEXT.html)::`conservativeRasterizationMode`, specifying the conservative rasterization mode are:

```c
// Provided by VK_EXT_conservative_rasterization
typedef enum VkConservativeRasterizationModeEXT {
    VK_CONSERVATIVE_RASTERIZATION_MODE_DISABLED_EXT = 0,
    VK_CONSERVATIVE_RASTERIZATION_MODE_OVERESTIMATE_EXT = 1,
    VK_CONSERVATIVE_RASTERIZATION_MODE_UNDERESTIMATE_EXT = 2,
} VkConservativeRasterizationModeEXT;
```

## Description

- [VK\_CONSERVATIVE\_RASTERIZATION\_MODE\_DISABLED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkConservativeRasterizationModeEXT.html) specifies that conservative rasterization is disabled and rasterization proceeds as normal.
- [VK\_CONSERVATIVE\_RASTERIZATION\_MODE\_OVERESTIMATE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkConservativeRasterizationModeEXT.html) specifies that conservative rasterization is enabled in overestimation mode.
- [VK\_CONSERVATIVE\_RASTERIZATION\_MODE\_UNDERESTIMATE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkConservativeRasterizationModeEXT.html) specifies that conservative rasterization is enabled in underestimation mode.

## See Also

[VK\_EXT\_conservative\_rasterization](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_conservative_rasterization.html), [VkPipelineRasterizationConservativeStateCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationConservativeStateCreateInfoEXT.html), [vkCmdSetConservativeRasterizationModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetConservativeRasterizationModeEXT.html)
