[**VkCopyBufferInfo2**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyBufferInfo2.html) — Structure specifying parameters of a buffer copy command

The `VkCopyBufferInfo2` structure is defined as:

```c
// Provided by VK_VERSION_1_3
typedef struct VkCopyBufferInfo2 {
    VkStructureType sType;
    const void* pNext;
    VkBuffer srcBuffer;
    VkBuffer dstBuffer;
    uint32_t regionCount;
    const VkBufferCopy2* pRegions;
} VkCopyBufferInfo2;
```

```c
// Provided by VK_KHR_copy_commands2
// Equivalent to VkCopyBufferInfo2
typedef VkCopyBufferInfo2 VkCopyBufferInfo2KHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `srcBuffer` is the source buffer.
- `dstBuffer` is the destination buffer.
- `regionCount` is the number of regions to copy.
- `pRegions` is a pointer to an array of [VkBufferCopy2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCopy2.html) structures specifying the regions to copy.

## Description

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyBufferInfo2.html#_description)

## See Also

[VK\_KHR\_copy\_commands2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_copy_commands2.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html), [VkBufferCopy2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCopy2.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdCopyBuffer2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyBuffer2.html), [vkCmdCopyBuffer2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyBuffer2.html)
