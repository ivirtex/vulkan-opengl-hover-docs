[**VkBufferCopy2**](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCopy2.html) — Structure specifying a buffer copy operation

The `VkBufferCopy2` structure is defined as:

```c
// Provided by VK_VERSION_1_3
typedef struct VkBufferCopy2 {
    VkStructureType sType;
    const void* pNext;
    VkDeviceSize srcOffset;
    VkDeviceSize dstOffset;
    VkDeviceSize size;
} VkBufferCopy2;
```

```c
// Provided by VK_KHR_copy_commands2
// Equivalent to VkBufferCopy2
typedef VkBufferCopy2 VkBufferCopy2KHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `srcOffset` is the starting offset in bytes from the start of `srcBuffer`.
- `dstOffset` is the starting offset in bytes from the start of `dstBuffer`.
- `size` is the number of bytes to copy.

### Valid Usage

- The `size` **must** be greater than `0`

## See Also

[VK\_KHR\_copy\_commands2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_copy_commands2.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkCopyBufferInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyBufferInfo2.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
