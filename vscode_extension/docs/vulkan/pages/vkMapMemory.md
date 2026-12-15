[**vkMapMemory**](https://docs.vulkan.org/refpages/latest/refpages/source/vkMapMemory.html) — Map a memory object into application address space

To retrieve a host virtual address pointer to a region of a mappable memory object, call:

```c
// Provided by VK_VERSION_1_0
VkResult vkMapMemory(
    VkDevice device,
    VkDeviceMemory memory,
    VkDeviceSize offset,
    VkDeviceSize size,
    VkMemoryMapFlags flags,
    void** ppData);
```

## Parameters

- `device` is the logical device that owns the memory.
- `memory` is the [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html) object to be mapped.
- `offset` is a zero-based byte offset from the beginning of the memory object.
- `size` is the size of the memory range to map, or [VK\_WHOLE\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_WHOLE_SIZE.html) to map from `offset` to the end of the allocation.
- `flags` is a bitmask of [VkMemoryMapFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryMapFlagBits.html) specifying additional parameters of the memory map operation.
- `ppData` is a pointer to a `void*` variable in which a host-accessible pointer to the beginning of the mapped range is returned. The value of the returned pointer minus `offset` **must** be aligned to [VkPhysicalDeviceLimits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLimits.html)::`minMemoryMapAlignment`.

## Description

After a successful call to `vkMapMemory` the memory object `memory` is considered to be currently *host mapped*.

> It is an application error to call `vkMapMemory` on a memory object that is already *host mapped*.

> `vkMapMemory` will fail if the implementation is unable to allocate an appropriately sized contiguous virtual address range, e.g. due to virtual address space fragmentation or platform limits. In such cases, `vkMapMemory` **must** return [VK\_ERROR\_MEMORY\_MAP\_FAILED](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html). The application **can** improve the likelihood of success by reducing the size of the mapped range and/or removing unneeded mappings using [vkUnmapMemory](https://docs.vulkan.org/refpages/latest/refpages/source/vkUnmapMemory.html).

`vkMapMemory` does not check whether the device memory is currently in use before returning the host-accessible pointer. The application **must** guarantee that any previously submitted command that writes to this range has completed before the host reads from or writes to that range, and that any previously submitted command that reads from that range has completed before the host writes to that region (see [here](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-submission-host-writes) for details on fulfilling such a guarantee). If the device memory was allocated without the [VK\_MEMORY\_PROPERTY\_HOST\_COHERENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) set, these guarantees **must** be made for an extended range: the application **must** round down the start of the range to the nearest multiple of [VkPhysicalDeviceLimits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLimits.html)::`nonCoherentAtomSize`, and round the end of the range up to the nearest multiple of [VkPhysicalDeviceLimits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLimits.html)::`nonCoherentAtomSize`.

While a range of device memory is host mapped, the application is responsible for synchronizing both device and host access to that memory range.

> It is important for the application developer to become meticulously familiar with all of the mechanisms described in the chapter on [Synchronization and Cache Control](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization) as they are crucial to maintaining memory access ordering.

Calling `vkMapMemory` is equivalent to calling [vkMapMemory2](https://docs.vulkan.org/refpages/latest/refpages/source/vkMapMemory2.html) with an empty `pNext` chain.

### Valid Usage

- `memory` **must** not be currently host mapped
- `offset` **must** be less than the size of `memory`
- If `size` is not equal to [VK\_WHOLE\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_WHOLE_SIZE.html), `size` **must** be greater than `0`
- If `size` is not equal to [VK\_WHOLE\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_WHOLE_SIZE.html), `size` **must** be less than or equal to the size of the `memory` minus `offset`
- `memory` **must** have been created with a memory type that reports [VK\_MEMORY\_PROPERTY\_HOST\_VISIBLE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html)
- `memory` **must** not have been allocated with multiple instances
- [VK\_MEMORY\_MAP\_PLACED\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryMapFlagBits.html) **must** not be set in `flags`

### Host Synchronization

- Host access to `memory` **must** be externally synchronized

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_MEMORY_MAP_FAILED`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkMemoryMapFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryMapFlags.html)
