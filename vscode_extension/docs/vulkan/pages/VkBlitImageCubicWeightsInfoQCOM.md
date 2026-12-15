[**VkBlitImageCubicWeightsInfoQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlitImageCubicWeightsInfoQCOM.html) — Structure specifying image blit cubic weight info

The `VkBlitImageCubicWeightsInfoQCOM` structure is defined as:

```c
// Provided by VK_QCOM_filter_cubic_weights
typedef struct VkBlitImageCubicWeightsInfoQCOM {
    VkStructureType sType;
    const void* pNext;
    VkCubicFilterWeightsQCOM cubicWeights;
} VkBlitImageCubicWeightsInfoQCOM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `cubicWeights` is a [VkCubicFilterWeightsQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkCubicFilterWeightsQCOM.html) value controlling cubic filter weights for the blit.

## See Also

[VK\_QCOM\_filter\_cubic\_weights](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_filter_cubic_weights.html), [VkCubicFilterWeightsQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkCubicFilterWeightsQCOM.html), [VkImageBlit2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageBlit2.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
