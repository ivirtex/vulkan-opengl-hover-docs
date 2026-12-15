[**VkSamplerYcbcrConversionYcbcrDegammaCreateInfoQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionYcbcrDegammaCreateInfoQCOM.html) — Structure specifying Y′CBCR degamma parameters

Applications **can** enable sRGB to linear conversion for the R, G, and B components of a Y′CBCR image during [sampling](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-YCbCr-degamma) by including a `VkSamplerYcbcrConversionYcbcrDegammaCreateInfoQCOM` structure in the `pNext` chain of [VkSamplerYcbcrConversionCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionCreateInfo.html).

The `VkSamplerYcbcrConversionYcbcrDegammaCreateInfoQCOM` structure is defined as:

```c
// Provided by VK_QCOM_ycbcr_degamma
typedef struct VkSamplerYcbcrConversionYcbcrDegammaCreateInfoQCOM {
    VkStructureType sType;
    void* pNext;
    VkBool32 enableYDegamma;
    VkBool32 enableCbCrDegamma;
} VkSamplerYcbcrConversionYcbcrDegammaCreateInfoQCOM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `enableYDegamma` indicates [sRGB to linear](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-YCbCr-degamma) conversion is enabled for the G component.
- `enableCbCrDegamma` indicates [sRGB to linear](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-YCbCr-degamma) conversion is enabled for the R and B components.

## See Also

[VK\_QCOM\_ycbcr\_degamma](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_ycbcr_degamma.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
