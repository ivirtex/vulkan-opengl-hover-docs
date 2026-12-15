[**vkAllocateMemory**](https://docs.vulkan.org/refpages/latest/refpages/source/vkAllocateMemory.html) — Allocate device memory

To allocate memory objects, call:

```c
// Provided by VK_VERSION_1_0
VkResult vkAllocateMemory(
    VkDevice device,
    const VkMemoryAllocateInfo* pAllocateInfo,
    const VkAllocationCallbacks* pAllocator,
    VkDeviceMemory* pMemory);
```

## Parameters

- `device` is the logical device that owns the memory.
- `pAllocateInfo` is a pointer to a [VkMemoryAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateInfo.html) structure describing parameters of the allocation. A successfully returned allocation **must** use the requested parameters — no substitution is permitted by the implementation.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.
- `pMemory` is a pointer to a [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html) handle in which information about the allocated memory is returned.

## Description

Allocations returned by `vkAllocateMemory` are guaranteed to meet any alignment requirement of the implementation. For example, if an implementation requires 128 byte alignment for images and 64 byte alignment for buffers, the device memory returned through this mechanism would be 128-byte aligned. This ensures that applications **can** correctly suballocate objects of different types (with potentially different alignment requirements) in the same memory object. If [VkBufferDeviceAddressAlignmentAllocateInfoVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferDeviceAddressAlignmentAllocateInfoVALVE.html) is included in the `pNext` chain of `pAllocateInfo`, the allocation requirements **can** be further increased to meet alignment requirements which are beyond the requirements imposed by the implementation. This increased alignment **can** only be observed through addresses returned by [vkGetBufferDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetBufferDeviceAddress.html). Acceleration structure alignment is outside the scope of this alignment. Such alignment **can** be enforced by [vkCreateAccelerationStructure2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateAccelerationStructure2KHR.html) which inherits the device address verbatim. If the parameters define an [import](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-import-operation) operation, and the same memory object is imported into multiple [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html) handles, [VkBufferDeviceAddressAlignmentAllocateInfoVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferDeviceAddressAlignmentAllocateInfoVALVE.html)::`alignment` **may** be ignored, and the implementation **may** use the alignment of an existing import of the same handle.

When memory is allocated, its contents are [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) with the following constraint:

- The result of operations accessing unprotected memory **must** not be a function of the contents of data protected memory objects, even if those memory objects were previously freed.

> The contents of memory allocated by one application **should** not be a function of data from protected memory objects of another application, even if those memory objects were previously freed.

The maximum number of valid memory allocations that **can** exist simultaneously within a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) **may** be restricted by implementation- or platform-dependent limits. The [`maxMemoryAllocationCount`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxMemoryAllocationCount) feature describes the number of allocations that **can** exist simultaneously before encountering these internal limits.

> For historical reasons, if `maxMemoryAllocationCount` is exceeded, some implementations may return [VK\_ERROR\_TOO\_MANY\_OBJECTS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html). Exceeding this limit will result in undefined behavior, and an application should not rely on the use of the returned error code in order to identify when the limit is reached.

> Many protected memory implementations involve complex hardware and system software support, and often have additional and much lower limits on the number of simultaneous protected memory allocations (from memory types with the [VK\_MEMORY\_PROPERTY\_PROTECTED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) property) than for non-protected memory allocations. These limits can be system-wide, and depend on a variety of factors outside of the Vulkan implementation, so they cannot be queried in Vulkan. Applications **should** use as few allocations as possible from such memory types by suballocating aggressively, and be prepared for allocation failure even when there is apparently plenty of capacity remaining in the memory heap. As a guideline, the Vulkan conformance test suite requires that at least 80 minimum-size allocations can exist concurrently when no other uses of protected memory are active in the system.

Some platforms **may** have a limit on the maximum size of a single allocation. For example, certain systems **may** fail to create allocations with a size greater than or equal to 4GB. Such a limit is implementation-dependent, and if such a failure occurs then the error [VK\_ERROR\_OUT\_OF\_DEVICE\_MEMORY](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) **must** be returned. This limit is advertised in [VkPhysicalDeviceMaintenance3Properties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMaintenance3Properties.html)::`maxMemoryAllocationSize`.

The cumulative memory size allocated to a heap **can** be limited by the size of the specified heap. In such cases, allocated memory is tracked on a per-device and per-heap basis. Some platforms allow overallocation into other heaps. The overallocation behavior **can** be specified through the `VK_AMD_memory_overallocation_behavior` extension.

If the `memoryTypeIndex` belongs to a heap with the [VK\_MEMORY\_HEAP\_TILE\_MEMORY\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeapFlagBits.html) bit included in its properties, this allocation is backed by tile memory, which is an on device cache. Unlike other heaps, allocations out of the tile memory will always have a starting address at the start of the heap and its contents are aliased with all other [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html) objects bound to the same range while executing within the same [*tile memory scope*](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-tile-heaps).

If the [VkPhysicalDevicePageableDeviceLocalMemoryFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePageableDeviceLocalMemoryFeaturesEXT.html)::`pageableDeviceLocalMemory` feature is enabled, memory allocations made from a heap that includes [VK\_MEMORY\_HEAP\_DEVICE\_LOCAL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeapFlagBits.html) in [VkMemoryHeap](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeap.html)::`flags` **may** be transparently moved to host-local memory allowing multiple applications to share device-local memory. If there is no space left in device-local memory when this new allocation is made, other allocations **may** be moved out transparently to make room. The operating system will determine which allocations to move to device-local memory or host-local memory based on platform-specific criteria. To help the operating system make good choices, the application **should** set the appropriate memory priority with [VkMemoryPriorityAllocateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPriorityAllocateInfoEXT.html) and adjust it as necessary with [vkSetDeviceMemoryPriorityEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetDeviceMemoryPriorityEXT.html). Higher priority allocations will be moved to device-local memory first.

Memory allocations made on heaps without the [VK\_MEMORY\_HEAP\_DEVICE\_LOCAL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeapFlagBits.html) property will not be transparently promoted to device-local memory by the operating system.

### Valid Usage

- `pAllocateInfo->allocationSize` **must** be less than or equal to [VkPhysicalDeviceMemoryProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMemoryProperties.html)::`memoryHeaps`\[memindex].`size` where `memindex` = [VkPhysicalDeviceMemoryProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMemoryProperties.html)::`memoryTypes`\[`pAllocateInfo->memoryTypeIndex`].`heapIndex` as returned by [vkGetPhysicalDeviceMemoryProperties](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceMemoryProperties.html) for the [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html) that `device` was created from
- `pAllocateInfo->memoryTypeIndex` **must** be less than [VkPhysicalDeviceMemoryProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMemoryProperties.html)::`memoryTypeCount` as returned by [vkGetPhysicalDeviceMemoryProperties](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceMemoryProperties.html) for the [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html) that `device` was created from
- If the [`deviceCoherentMemory`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-deviceCoherentMemory) feature is not enabled, `pAllocateInfo->memoryTypeIndex` **must** not identify a memory type supporting [VK\_MEMORY\_PROPERTY\_DEVICE\_COHERENT\_BIT\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html)
- There **must** be less than `VkPhysicalDeviceLimits`::`maxMemoryAllocationCount` device memory allocations currently allocated on the device
- If the [`tileMemoryHeap`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-tileMemoryHeap) feature is not enabled, `pAllocateInfo->memoryTypeIndex` **must** not identify a memory type that corresponds to a [VkMemoryHeap](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeap.html) with the [VK\_MEMORY\_HEAP\_TILE\_MEMORY\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeapFlagBits.html) property

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_INVALID_EXTERNAL_HANDLE`, `VK_ERROR_INVALID_OPAQUE_CAPTURE_ADDRESS_KHR`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html), [VkMemoryAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateInfo.html)
