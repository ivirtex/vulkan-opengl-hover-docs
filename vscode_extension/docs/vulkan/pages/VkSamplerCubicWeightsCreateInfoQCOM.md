[**VkSamplerCubicWeightsCreateInfoQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCubicWeightsCreateInfoQCOM.html) — Structure specifying sampler cubic weights

The `VkSamplerCubicWeightsCreateInfoQCOM` structure is defined as:

```c
// Provided by VK_QCOM_filter_cubic_weights
typedef struct VkSamplerCubicWeightsCreateInfoQCOM {
    VkStructureType sType;
    const void* pNext;
    VkCubicFilterWeightsQCOM cubicWeights;
} VkSamplerCubicWeightsCreateInfoQCOM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `cubicWeights` is a [VkCubicFilterWeightsQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkCubicFilterWeightsQCOM.html) value controlling which cubic weights are used.

## Description

If the `pNext` chain of [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html) includes a `VkSamplerCubicWeightsCreateInfoQCOM` structure, then that structure specifies which cubic weights are used.

If that structure is not present, `cubicWeights` is considered to be [VK\_CUBIC\_FILTER\_WEIGHTS\_CATMULL\_ROM\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkCubicFilterWeightsQCOM.html).

## See Also

[VK\_QCOM\_filter\_cubic\_weights](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_filter_cubic_weights.html), [VkCubicFilterWeightsQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkCubicFilterWeightsQCOM.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
