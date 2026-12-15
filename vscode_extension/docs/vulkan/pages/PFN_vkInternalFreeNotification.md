[**PFN_vkInternalFreeNotification**](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkInternalFreeNotification.html) — Application-defined memory free notification function

The type of `pfnInternalFree` is:

```c
// Provided by VK_VERSION_1_0
typedef void (*PFN_vkInternalFreeNotification)(
    void* pUserData,
    size_t size,
    VkInternalAllocationType allocationType,
    VkSystemAllocationScope allocationScope);
```

## Parameters

- `pUserData` is the value specified for [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html)::`pUserData` in the allocator specified by the application.
- `size` is the requested size of an allocation.
- `allocationType` is a [VkInternalAllocationType](https://docs.vulkan.org/refpages/latest/refpages/source/VkInternalAllocationType.html) value specifying the requested type of an allocation.
- `allocationScope` is a [VkSystemAllocationScope](https://docs.vulkan.org/refpages/latest/refpages/source/VkSystemAllocationScope.html) value specifying the allocation scope of the lifetime of the allocation, as

## Description

```
described link:https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-host-allocation-scope[here^].
```

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkInternalAllocationType](https://docs.vulkan.org/refpages/latest/refpages/source/VkInternalAllocationType.html), [VkSystemAllocationScope](https://docs.vulkan.org/refpages/latest/refpages/source/VkSystemAllocationScope.html)
