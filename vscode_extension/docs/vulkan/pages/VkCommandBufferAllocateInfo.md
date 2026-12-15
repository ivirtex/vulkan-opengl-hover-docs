[**VkCommandBufferAllocateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferAllocateInfo.html) — Structure specifying the allocation parameters for command buffer object

The `VkCommandBufferAllocateInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkCommandBufferAllocateInfo {
    VkStructureType sType;
    const void* pNext;
    VkCommandPool commandPool;
    VkCommandBufferLevel level;
    uint32_t commandBufferCount;
} VkCommandBufferAllocateInfo;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `commandPool` is the command pool from which the command buffers are allocated.
- `level` is a [VkCommandBufferLevel](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferLevel.html) value specifying the command buffer level.
- `commandBufferCount` is the number of command buffers to allocate from the pool.

### Host Synchronization

- Host access to `commandPool` **must** be externally synchronized

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkCommandBufferLevel](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferLevel.html), [VkCommandPool](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandPool.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkAllocateCommandBuffers](https://docs.vulkan.org/refpages/latest/refpages/source/vkAllocateCommandBuffers.html)
