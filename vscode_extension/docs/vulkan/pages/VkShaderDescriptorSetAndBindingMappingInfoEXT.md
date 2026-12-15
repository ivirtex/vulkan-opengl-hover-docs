[**VkShaderDescriptorSetAndBindingMappingInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderDescriptorSetAndBindingMappingInfoEXT.html) — Structure specifying mappings from shader resources to descriptor heaps

The `VkShaderDescriptorSetAndBindingMappingInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_descriptor_heap
typedef struct VkShaderDescriptorSetAndBindingMappingInfoEXT {
    VkStructureType sType;
    const void* pNext;
    uint32_t mappingCount;
    const VkDescriptorSetAndBindingMappingEXT* pMappings;
} VkShaderDescriptorSetAndBindingMappingInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `mappingCount` is the number of elements in `pMappings`.
- `pMappings` is a pointer to an array of [VkDescriptorSetAndBindingMappingEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetAndBindingMappingEXT.html) structures specifying mappings for a set of descriptors.

## Description

Including this structure in the `pNext` chain of [VkPipelineShaderStageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageCreateInfo.html) will set mappings for the shader defined by that structure. Similarly, including this structure in the `pNext` chain of a [VkShaderCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCreateInfoEXT.html) with a `codeType` of [VK\_SHADER\_CODE\_TYPE\_SPIRV\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCodeTypeEXT.html) will set mappings for that shader.

If this structure is not present, it is equivalent to setting `mappingCount` to 0.

### Valid Usage

- Any two elements of `pMappings` **must** not have the same value of `descriptorSet`, an overlapping range specified by `firstBinding` and `bindingCount`, and any overlapping bits in `resourceMask`

## See Also

[VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html), [VkDescriptorSetAndBindingMappingEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetAndBindingMappingEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
