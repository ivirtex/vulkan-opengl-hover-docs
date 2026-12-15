[**VkFragmentShadingRateCombinerOpKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkFragmentShadingRateCombinerOpKHR.html) — Control how fragment shading rates are combined

The equation used for each combiner operation is defined by [VkFragmentShadingRateCombinerOpKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFragmentShadingRateCombinerOpKHR.html):

```c
// Provided by VK_KHR_fragment_shading_rate
typedef enum VkFragmentShadingRateCombinerOpKHR {
    VK_FRAGMENT_SHADING_RATE_COMBINER_OP_KEEP_KHR = 0,
    VK_FRAGMENT_SHADING_RATE_COMBINER_OP_REPLACE_KHR = 1,
    VK_FRAGMENT_SHADING_RATE_COMBINER_OP_MIN_KHR = 2,
    VK_FRAGMENT_SHADING_RATE_COMBINER_OP_MAX_KHR = 3,
    VK_FRAGMENT_SHADING_RATE_COMBINER_OP_MUL_KHR = 4,
} VkFragmentShadingRateCombinerOpKHR;
```

## Description

- [VK\_FRAGMENT\_SHADING\_RATE\_COMBINER\_OP\_KEEP\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFragmentShadingRateCombinerOpKHR.html) specifies a combiner operation of combine(Axy,Bxy) = Axy.
- [VK\_FRAGMENT\_SHADING\_RATE\_COMBINER\_OP\_REPLACE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFragmentShadingRateCombinerOpKHR.html) specifies a combiner operation of combine(Axy,Bxy) = Bxy.
- [VK\_FRAGMENT\_SHADING\_RATE\_COMBINER\_OP\_MIN\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFragmentShadingRateCombinerOpKHR.html) specifies a combiner operation of combine(Axy,Bxy) = min(Axy,Bxy).
- [VK\_FRAGMENT\_SHADING\_RATE\_COMBINER\_OP\_MAX\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFragmentShadingRateCombinerOpKHR.html) specifies a combiner operation of combine(Axy,Bxy) = max(Axy,Bxy).
- [VK\_FRAGMENT\_SHADING\_RATE\_COMBINER\_OP\_MUL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFragmentShadingRateCombinerOpKHR.html) specifies a combiner operation of combine(Axy,Bxy) = Axy\*Bxy.

where combine(Axy,Bxy) is the combine operation, and Axy and Bxy are the inputs to the operation.

If [`fragmentShadingRateStrictMultiplyCombiner`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-fragmentShadingRateStrictMultiplyCombiner) is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), using [VK\_FRAGMENT\_SHADING\_RATE\_COMBINER\_OP\_MUL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFragmentShadingRateCombinerOpKHR.html) with values of 1 for both A and B in the same dimension results in the value 2 being produced for that dimension. See the definition of [`fragmentShadingRateStrictMultiplyCombiner`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-fragmentShadingRateStrictMultiplyCombiner) for more information.

These operations are performed in a component-wise fashion.

## See Also

[VK\_KHR\_fragment\_shading\_rate](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_fragment_shading_rate.html), [VkPipelineFragmentShadingRateEnumStateCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineFragmentShadingRateEnumStateCreateInfoNV.html), [VkPipelineFragmentShadingRateStateCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineFragmentShadingRateStateCreateInfoKHR.html), [vkCmdSetFragmentShadingRateEnumNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetFragmentShadingRateEnumNV.html), [vkCmdSetFragmentShadingRateKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetFragmentShadingRateKHR.html)
