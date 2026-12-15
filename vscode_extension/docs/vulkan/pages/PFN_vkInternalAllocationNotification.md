[**PFN_vkInternalAllocationNotification**](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkInternalAllocationNotification.html) — Application-defined memory allocation notification function

The type of `pfnInternalAllocation` is:

```c
// Provided by VK_VERSION_1_0
typedef void (*PFN_vkInternalAllocationNotification)(
    void* pUserData,
    size_t size,
    VkInternalAllocationType allocationType,
    VkSystemAllocationScope allocationScope);
```

## Parameters

- `pUserData` is the value specified for [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html)::`pUserData` in the allocator specified by the application.
- `size` is the requested size of an allocation.
- `allocationType` is a [VkInternalAllocationType](https://docs.vulkan.org/refpages/latest/refpages/source/VkInternalAllocationType.html) value specifying the requested type of an allocation.
- `allocationScope` is a [VkSystemAllocationScope](https://docs.vulkan.org/refpages/latest/refpages/source/VkSystemAllocationScope.html) value specifying the allocation scope of the lifetime of the allocation, as described [here](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-host-allocation-scope).

## Description

This is a purely informational callback.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkInternalAllocationType](https://docs.vulkan.org/refpages/latest/refpages/source/VkInternalAllocationType.html), [VkSystemAllocationScope](https://docs.vulkan.org/refpages/latest/refpages/source/VkSystemAllocationScope.html)
