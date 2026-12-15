[**VkBufferCreateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateInfo.html) — Structure specifying the parameters of a newly created buffer object

The `VkBufferCreateInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkBufferCreateInfo {
    VkStructureType sType;
    const void* pNext;
    VkBufferCreateFlags flags;
    VkDeviceSize size;
    VkBufferUsageFlags usage;
    VkSharingMode sharingMode;
    uint32_t queueFamilyIndexCount;
    const uint32_t* pQueueFamilyIndices;
} VkBufferCreateInfo;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkBufferCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateFlagBits.html) specifying additional parameters of the buffer.
- `size` is the size in bytes of the buffer to be created.
- `usage` is a bitmask of [VkBufferUsageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) specifying allowed usages of the buffer.
- `sharingMode` is a [VkSharingMode](https://docs.vulkan.org/refpages/latest/refpages/source/VkSharingMode.html) value specifying the sharing mode of the buffer when it will be accessed by multiple queue families.
- `queueFamilyIndexCount` is the number of entries in the `pQueueFamilyIndices` array.
- `pQueueFamilyIndices` is a pointer to an array of queue families that will access this buffer. It is ignored if `sharingMode` is not [VK\_SHARING\_MODE\_CONCURRENT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSharingMode.html).

## Description

`usage` defines the [effective usage flags](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-effective-flags) for the buffer. If the `pNext` chain includes a [VkBufferUsageFlags2CreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlags2CreateInfo.html) structure, `usage` is ignored, and the effective usage flags are defined by [VkBufferUsageFlags2CreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlags2CreateInfo.html)::`usage`.

If [VkBufferDeviceAddressAlignmentAllocateInfoVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferDeviceAddressAlignmentAllocateInfoVALVE.html) is included in the `pNext` chain, and a sparse buffer is being created, the alignment for buffer device addresses **can** be controlled. For non-sparse buffers, alignment requirements are specified at device memory allocation time in [vkAllocateMemory](https://docs.vulkan.org/refpages/latest/refpages/source/vkAllocateMemory.html) instead. For implementations which allocate buffer device addresses regardless at buffer create time, the implementation is expected to allocate buffer device addresses with alignment equal to [`maxBufferDeviceAddressAllocationAlignment`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxBufferDeviceAddressAllocationAlignment), effectively ignoring any application-requested alignment.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateInfo.html#_description)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkBufferConstraintsInfoFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferConstraintsInfoFUCHSIA.html), [VkBufferCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateFlags.html), [VkBufferUsageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlags.html), [VkDeviceBufferMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceBufferMemoryRequirements.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkSharingMode](https://docs.vulkan.org/refpages/latest/refpages/source/VkSharingMode.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreateBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateBuffer.html)
