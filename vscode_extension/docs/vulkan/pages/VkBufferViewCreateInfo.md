[**VkBufferViewCreateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferViewCreateInfo.html) — Structure specifying parameters of a newly created buffer view

The `VkBufferViewCreateInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkBufferViewCreateInfo {
    VkStructureType sType;
    const void* pNext;
    VkBufferViewCreateFlags flags;
    VkBuffer buffer;
    VkFormat format;
    VkDeviceSize offset;
    VkDeviceSize range;
} VkBufferViewCreateInfo;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is reserved for future use.
- `buffer` is a [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html) on which the view will be created.
- `format` is a [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) describing the format of the data elements in the buffer.
- `offset` is an offset in bytes from the base address of the buffer. Accesses to the buffer view from shaders use addressing that is relative to this starting offset.
- `range` is a size in bytes of the buffer view. If `range` is equal to [VK\_WHOLE\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_WHOLE_SIZE.html), the range from `offset` to the end of the buffer is used. If [VK\_WHOLE\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_WHOLE_SIZE.html) is used and the remaining size of the buffer is not a multiple of the [texel block size](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#texel-block-size) of `format`, the nearest smaller multiple is used.

## Description

The buffer view has a *buffer view usage* identifying which descriptor types can be created from it. This usage **can** be defined by including the [VkBufferUsageFlags2CreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlags2CreateInfo.html) structure in the `pNext` chain, and specifying the `usage` value there. If this structure is not included, it is equal to the [VkBufferCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateInfo.html)::`usage` value used to create `buffer`.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferViewCreateInfo.html#_description)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html), [VkBufferViewCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferViewCreateFlags.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreateBufferView](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateBufferView.html)
