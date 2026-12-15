[**VkFenceCreateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceCreateInfo.html) — Structure specifying parameters of a newly created fence

The `VkFenceCreateInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkFenceCreateInfo {
    VkStructureType sType;
    const void* pNext;
    VkFenceCreateFlags flags;
} VkFenceCreateInfo;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkFenceCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceCreateFlagBits.html) specifying the initial state and behavior of the fence.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkFenceCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceCreateFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreateFence](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateFence.html)
