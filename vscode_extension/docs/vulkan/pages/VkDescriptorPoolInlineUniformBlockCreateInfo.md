[**VkDescriptorPoolInlineUniformBlockCreateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolInlineUniformBlockCreateInfo.html) — Structure specifying the maximum number of inline uniform block bindings of a newly created descriptor pool

In order to be able to allocate descriptor sets having [inline uniform block](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-inlineuniformblock) bindings the descriptor pool **must** be created with specifying the inline uniform block binding capacity of the descriptor pool, in addition to the total inline uniform data capacity in bytes which is specified through a [VkDescriptorPoolSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolSize.html) structure with a `descriptorType` value of [VK\_DESCRIPTOR\_TYPE\_INLINE\_UNIFORM\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html). This **can** be done by adding a `VkDescriptorPoolInlineUniformBlockCreateInfo` structure to the `pNext` chain of [VkDescriptorPoolCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolCreateInfo.html).

The `VkDescriptorPoolInlineUniformBlockCreateInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_3
typedef struct VkDescriptorPoolInlineUniformBlockCreateInfo {
    VkStructureType sType;
    const void* pNext;
    uint32_t maxInlineUniformBlockBindings;
} VkDescriptorPoolInlineUniformBlockCreateInfo;
```

```c
// Provided by VK_EXT_inline_uniform_block
// Equivalent to VkDescriptorPoolInlineUniformBlockCreateInfo
typedef VkDescriptorPoolInlineUniformBlockCreateInfo VkDescriptorPoolInlineUniformBlockCreateInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `maxInlineUniformBlockBindings` is the number of inline uniform block bindings to allocate.

## See Also

[VK\_EXT\_inline\_uniform\_block](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_inline_uniform_block.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
