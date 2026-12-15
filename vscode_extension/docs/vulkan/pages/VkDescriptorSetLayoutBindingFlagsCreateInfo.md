[**VkDescriptorSetLayoutBindingFlagsCreateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutBindingFlagsCreateInfo.html) — Structure specifying creation flags for descriptor set layout bindings

If the `pNext` chain of a [VkDescriptorSetLayoutCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutCreateInfo.html) structure includes a [VkDescriptorSetLayoutBindingFlagsCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutBindingFlagsCreateInfo.html) structure, then that structure includes an array of flags, one for each descriptor set layout binding.

The [VkDescriptorSetLayoutBindingFlagsCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutBindingFlagsCreateInfo.html) structure is defined as:

```c
// Provided by VK_VERSION_1_2
typedef struct VkDescriptorSetLayoutBindingFlagsCreateInfo {
    VkStructureType sType;
    const void* pNext;
    uint32_t bindingCount;
    const VkDescriptorBindingFlags* pBindingFlags;
} VkDescriptorSetLayoutBindingFlagsCreateInfo;
```

```c
// Provided by VK_EXT_descriptor_indexing
// Equivalent to VkDescriptorSetLayoutBindingFlagsCreateInfo
typedef VkDescriptorSetLayoutBindingFlagsCreateInfo VkDescriptorSetLayoutBindingFlagsCreateInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `bindingCount` is zero or the number of elements in `pBindingFlags`.
- `pBindingFlags` is a pointer to an array of [VkDescriptorBindingFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorBindingFlags.html) bitfields, one for each descriptor set layout binding.

## Description

If `bindingCount` is zero or if this structure is not included in the `pNext` chain, the [VkDescriptorBindingFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorBindingFlags.html) for each descriptor set layout binding is considered to be zero. Otherwise, the descriptor set layout binding at [VkDescriptorSetLayoutCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutCreateInfo.html)::`pBindings`\[i] uses the flags in `pBindingFlags`\[i].

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutBindingFlagsCreateInfo.html#_description)

## See Also

[VK\_EXT\_descriptor\_indexing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_indexing.html), [VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VkDescriptorBindingFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorBindingFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
