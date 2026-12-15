[**PFN_vkFreeFunction**](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkFreeFunction.html) — Application-defined memory free function

The type of `pfnFree` is:

```c
// Provided by VK_VERSION_1_0
typedef void (*PFN_vkFreeFunction)(
    void* pUserData,
    void* pMemory);
```

## Parameters

- `pUserData` is the value specified for [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html)::`pUserData` in the allocator specified by the application.
- `pMemory` is the allocation to be freed.

## Description

`pMemory` **may** be `NULL`, which the callback **must** handle safely. If `pMemory` is non-`NULL`, it **must** be a pointer previously allocated by `pfnAllocation` or `pfnReallocation`. The application **should** free this memory.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html)
