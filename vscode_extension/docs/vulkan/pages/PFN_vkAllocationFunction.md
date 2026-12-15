[**PFN_vkAllocationFunction**](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkAllocationFunction.html) — Application-defined memory allocation function

The type of `pfnAllocation` is:

```c
// Provided by VK_VERSION_1_0
typedef void* (*PFN_vkAllocationFunction)(
    void* pUserData,
    size_t size,
    size_t alignment,
    VkSystemAllocationScope allocationScope);
```

## Parameters

- `pUserData` is the value specified for [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html)::`pUserData` in the allocator specified by the application.
- `size` is the size in bytes of the requested allocation.
- `alignment` is the requested alignment of the allocation in bytes and **must** be a power of two.
- `allocationScope` is a [VkSystemAllocationScope](https://docs.vulkan.org/refpages/latest/refpages/source/VkSystemAllocationScope.html) value specifying the allocation scope of the lifetime of the allocation, as described [here](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-host-allocation-scope).

## Description

If `pfnAllocation` is unable to allocate the requested memory, it **must** return `NULL`. If the allocation was successful, it **must** return a valid pointer to memory allocation containing at least `size` bytes, and with the pointer value being a multiple of `alignment`.

> Correct Vulkan operation **cannot** be assumed if the application does not follow these rules.
>
> For example, `pfnAllocation` (or `pfnReallocation`) could cause termination of running Vulkan instance(s) on a failed allocation for debugging purposes, either directly or indirectly. In these circumstances, it **cannot** be assumed that any part of any affected [VkInstance](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstance.html) objects are going to operate correctly (even [vkDestroyInstance](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyInstance.html)), and the application **must** ensure it cleans up properly via other means (e.g. process termination).

If `pfnAllocation` returns `NULL`, and if the implementation is unable to continue correct processing of the current command without the requested allocation, it **must** treat this as a runtime error, and generate [VK\_ERROR\_OUT\_OF\_HOST\_MEMORY](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) at the appropriate time for the command in which the condition was detected, as described in [Return Codes](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-errorcodes).

If the implementation is able to continue correct processing of the current command without the requested allocation, then it **may** do so, and **must** not generate [VK\_ERROR\_OUT\_OF\_HOST\_MEMORY](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) as a result of this failed allocation.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkSystemAllocationScope](https://docs.vulkan.org/refpages/latest/refpages/source/VkSystemAllocationScope.html)
