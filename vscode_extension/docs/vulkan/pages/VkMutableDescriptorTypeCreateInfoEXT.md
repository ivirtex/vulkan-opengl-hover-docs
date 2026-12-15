[**VkMutableDescriptorTypeCreateInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkMutableDescriptorTypeCreateInfoEXT.html) — Structure describing the list of possible active descriptor types for mutable type descriptors

If the `pNext` chain of a [VkDescriptorSetLayoutCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutCreateInfo.html) or [VkDescriptorPoolCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolCreateInfo.html) structure includes a [VkMutableDescriptorTypeCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMutableDescriptorTypeCreateInfoEXT.html) structure, then that structure specifies information about the possible descriptor types for mutable descriptor types.

The `VkMutableDescriptorTypeCreateInfoEXT` structure is defined as:

> This functionality is superseded by [VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-descriptor-sets) for more information.

```c
// Provided by VK_EXT_mutable_descriptor_type
typedef struct VkMutableDescriptorTypeCreateInfoEXT {
    VkStructureType                          sType;
    const void*                              pNext;
    uint32_t                                 mutableDescriptorTypeListCount;
    const VkMutableDescriptorTypeListEXT*    pMutableDescriptorTypeLists;
} VkMutableDescriptorTypeCreateInfoEXT;
```

```c
// Provided by VK_VALVE_mutable_descriptor_type
// Equivalent to VkMutableDescriptorTypeCreateInfoEXT
typedef VkMutableDescriptorTypeCreateInfoEXT VkMutableDescriptorTypeCreateInfoVALVE;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `mutableDescriptorTypeListCount` is the number of elements in `pMutableDescriptorTypeLists`.
- `pMutableDescriptorTypeLists` is a pointer to an array of `VkMutableDescriptorTypeListEXT` structures.

## Description

If `mutableDescriptorTypeListCount` is zero or if this structure is not included in the `pNext` chain, the [VkMutableDescriptorTypeListEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMutableDescriptorTypeListEXT.html) for each element is considered to be zero or `NULL` for each member. Otherwise, the descriptor set layout binding at [VkDescriptorSetLayoutCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutCreateInfo.html)::`pBindings`\[i] uses the descriptor type lists in [VkMutableDescriptorTypeCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMutableDescriptorTypeCreateInfoEXT.html)::`pMutableDescriptorTypeLists`\[i].

## See Also

[VK\_EXT\_mutable\_descriptor\_type](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_mutable_descriptor_type.html), [VK\_VALVE\_mutable\_descriptor\_type](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VALVE_mutable_descriptor_type.html), [VkMutableDescriptorTypeListEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMutableDescriptorTypeListEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
