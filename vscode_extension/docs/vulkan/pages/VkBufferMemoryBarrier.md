[**VkBufferMemoryBarrier**](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferMemoryBarrier.html) — Structure specifying a buffer memory barrier

The `VkBufferMemoryBarrier` structure is defined as:

> This functionality is superseded by [VkBufferMemoryBarrier2](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#VkBufferMemoryBarrier2). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#deprecation-sync2) for more information.

```c
// Provided by VK_VERSION_1_0
typedef struct VkBufferMemoryBarrier {
    VkStructureType    sType;
    const void*        pNext;
    VkAccessFlags      srcAccessMask;
    VkAccessFlags      dstAccessMask;
    uint32_t           srcQueueFamilyIndex;
    uint32_t           dstQueueFamilyIndex;
    VkBuffer           buffer;
    VkDeviceSize       offset;
    VkDeviceSize       size;
} VkBufferMemoryBarrier;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `srcAccessMask` is a bitmask of [VkAccessFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html) specifying a [source access mask](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-access-masks).
- `dstAccessMask` is a bitmask of [VkAccessFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html) specifying a [destination access mask](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-access-masks).
- `srcQueueFamilyIndex` is the source queue family for a [queue family ownership transfer](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-queue-transfers).
- `dstQueueFamilyIndex` is the destination queue family for a [queue family ownership transfer](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-queue-transfers).
- `buffer` is a handle to the buffer whose backing memory is affected by the barrier.
- `offset` is an offset in bytes into the backing memory for `buffer`; this is relative to the base offset as bound to the buffer (see [vkBindBufferMemory](https://docs.vulkan.org/refpages/latest/refpages/source/vkBindBufferMemory.html)).
- `size` is a size in bytes of the affected area of backing memory for `buffer`, or [VK\_WHOLE\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_WHOLE_SIZE.html) to use the range from `offset` to the end of the buffer.

## Description

The first [access scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-access-scopes) is limited to access to memory through the specified buffer range, via access types in the [source access mask](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-access-masks) specified by `srcAccessMask` and, if a [VkMemoryBarrierAccessFlags3KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryBarrierAccessFlags3KHR.html) is passed in `pNext`, `srcAccessMask3`. If the source access mask includes [VK\_ACCESS\_HOST\_WRITE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html), a [memory domain operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-available-and-visible) is performed where available memory in the host domain is also made available to the device domain.

The second [access scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-access-scopes) is limited to access to memory through the specified buffer range, via access types in the [destination access mask](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-access-masks) specified by `dstAccessMask` and, if a [VkMemoryBarrierAccessFlags3KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryBarrierAccessFlags3KHR.html) is passed in `pNext`, `dstAccessMask3`. If the destination access mask includes [VK\_ACCESS\_HOST\_WRITE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html) or [VK\_ACCESS\_HOST\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html), a [memory domain operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-available-and-visible) is performed where available memory in the device domain is also made available to the host domain.

> Host writes to device memory that was allocated without [VK\_MEMORY\_PROPERTY\_HOST\_COHERENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) have to be flushed with [vkFlushMappedMemoryRanges](https://docs.vulkan.org/refpages/latest/refpages/source/vkFlushMappedMemoryRanges.html) before they can be accessed safely on the device. Similarly, device writes to such memory have to be invalidated with [vkInvalidateMappedMemoryRanges](https://docs.vulkan.org/refpages/latest/refpages/source/vkInvalidateMappedMemoryRanges.html) before they can be accessed safely on the host.
>
> Memory allocated with [VK\_MEMORY\_PROPERTY\_HOST\_COHERENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) does not need to have these additional operations performed.

If `srcQueueFamilyIndex` is not equal to `dstQueueFamilyIndex`, and `srcQueueFamilyIndex` is equal to the current queue family, then the memory barrier defines a [queue family release operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-queue-transfers-release) for the specified buffer range, and if `dependencyFlags` did not include [VK\_DEPENDENCY\_QUEUE\_FAMILY\_OWNERSHIP\_TRANSFER\_USE\_ALL\_STAGES\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDependencyFlagBits.html), the second synchronization scope of the calling command does not apply to this operation.

If `dstQueueFamilyIndex` is not equal to `srcQueueFamilyIndex`, and `dstQueueFamilyIndex` is equal to the current queue family, then the memory barrier defines a [queue family acquire operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-queue-transfers-acquire) for the specified buffer range, and if `dependencyFlags` did not include [VK\_DEPENDENCY\_QUEUE\_FAMILY\_OWNERSHIP\_TRANSFER\_USE\_ALL\_STAGES\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDependencyFlagBits.html), the first synchronization scope of the calling command does not apply to this operation.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferMemoryBarrier.html#_description)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkAccessFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlags.html), [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdPipelineBarrier](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPipelineBarrier.html), [vkCmdWaitEvents](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWaitEvents.html)
