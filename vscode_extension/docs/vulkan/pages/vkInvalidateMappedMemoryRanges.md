[**vkInvalidateMappedMemoryRanges**](https://docs.vulkan.org/refpages/latest/refpages/source/vkInvalidateMappedMemoryRanges.html) — Invalidate ranges of mapped memory objects

To invalidate ranges of non-coherent memory from the host caches, call:

```c
// Provided by VK_VERSION_1_0
VkResult vkInvalidateMappedMemoryRanges(
    VkDevice device,
    uint32_t memoryRangeCount,
    const VkMappedMemoryRange* pMemoryRanges);
```

## Parameters

- `device` is the logical device that owns the memory ranges.
- `memoryRangeCount` is the length of the `pMemoryRanges` array.
- `pMemoryRanges` is a pointer to an array of [VkMappedMemoryRange](https://docs.vulkan.org/refpages/latest/refpages/source/VkMappedMemoryRange.html) structures describing the memory ranges to invalidate.

## Description

`vkInvalidateMappedMemoryRanges` guarantees that device writes to the memory ranges described by `pMemoryRanges`, which have been made available to the host memory domain using the [VK\_ACCESS\_HOST\_WRITE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html) and [VK\_ACCESS\_HOST\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html) [access types](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-access-types), are made visible to the host. If a range of non-coherent memory is written by the host and then invalidated without first being flushed, its contents are [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison).

The first [synchronization scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-scopes) includes all host operations that happened-before it, as defined by the host memory model.

> This function does not synchronize with device operations directly - other host [synchronization operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization) that depend on device operations such as [vkWaitForFences](https://docs.vulkan.org/refpages/latest/refpages/source/vkWaitForFences.html) must be executed beforehand. So for any non-coherent device write to be made visible to the host, there has to be a dependency chain along the following lines:
>
> 1. Device write
> 2. Device memory barrier including host reads in its second scope
> 3. Signal on the device (e.g. a [fence signal operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-fences-signaling))
> 4. Wait on the host (e.g. [vkWaitForFences](https://docs.vulkan.org/refpages/latest/refpages/source/vkWaitForFences.html))
> 5. [vkInvalidateMappedMemoryRanges](https://docs.vulkan.org/refpages/latest/refpages/source/vkInvalidateMappedMemoryRanges.html)

The second [synchronization scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-scopes) includes all host operations that happen-after it, as defined by the host memory model.

The first [access scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-access-scopes) is empty.

The second [access scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-access-scopes) includes host reads to the specified memory ranges.

> When a device write to a memory location is made visible to the host in this way, each whole aligned set of [`nonCoherentAtomSize`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-nonCoherentAtomSize) bytes that the memory location exists in will also be made visible as if they were written by the device. For example, with a `nonCoherentAtomSize` of 128, if an application writes to the first byte of a memory object on the device, the first 128 bytes of the memory object will be made visible by this command. While the value of the following 127 bytes will be unchanged, this does count as an access for the purpose of synchronization, so care must be taken to avoid data races.

> Mapping non-coherent memory does not implicitly invalidate that memory.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkMappedMemoryRange](https://docs.vulkan.org/refpages/latest/refpages/source/VkMappedMemoryRange.html)
