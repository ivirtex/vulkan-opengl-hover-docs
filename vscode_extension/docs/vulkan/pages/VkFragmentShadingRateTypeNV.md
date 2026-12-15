[**VkFragmentShadingRateTypeNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkFragmentShadingRateTypeNV.html) — Enumeration with fragment shading rate types

The [VkFragmentShadingRateTypeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkFragmentShadingRateTypeNV.html) enumerated type specifies whether a graphics pipeline gets its pipeline fragment shading rates and combiners from the [VkPipelineFragmentShadingRateEnumStateCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineFragmentShadingRateEnumStateCreateInfoNV.html) structure or the [VkPipelineFragmentShadingRateStateCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineFragmentShadingRateStateCreateInfoKHR.html) structure.

```c
// Provided by VK_NV_fragment_shading_rate_enums
typedef enum VkFragmentShadingRateTypeNV {
    VK_FRAGMENT_SHADING_RATE_TYPE_FRAGMENT_SIZE_NV = 0,
    VK_FRAGMENT_SHADING_RATE_TYPE_ENUMS_NV = 1,
} VkFragmentShadingRateTypeNV;
```

## Description

- [VK\_FRAGMENT\_SHADING\_RATE\_TYPE\_FRAGMENT\_SIZE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkFragmentShadingRateTypeNV.html) specifies that a graphics pipeline should obtain its pipeline fragment shading rate and shading rate combiner state from the [VkPipelineFragmentShadingRateStateCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineFragmentShadingRateStateCreateInfoKHR.html) structure and that any state specified by the [VkPipelineFragmentShadingRateEnumStateCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineFragmentShadingRateEnumStateCreateInfoNV.html) structure should be ignored.
- [VK\_FRAGMENT\_SHADING\_RATE\_TYPE\_ENUMS\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkFragmentShadingRateTypeNV.html) specifies that a graphics pipeline should obtain its pipeline fragment shading rate and shading rate combiner state from the [VkPipelineFragmentShadingRateEnumStateCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineFragmentShadingRateEnumStateCreateInfoNV.html) structure and that any state specified by the [VkPipelineFragmentShadingRateStateCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineFragmentShadingRateStateCreateInfoKHR.html) structure should be ignored.

## See Also

[VK\_NV\_fragment\_shading\_rate\_enums](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_fragment_shading_rate_enums.html), [VkPipelineFragmentShadingRateEnumStateCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineFragmentShadingRateEnumStateCreateInfoNV.html)
