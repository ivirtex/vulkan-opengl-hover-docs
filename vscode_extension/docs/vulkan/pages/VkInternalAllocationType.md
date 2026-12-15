[**VkInternalAllocationType**](https://docs.vulkan.org/refpages/latest/refpages/source/VkInternalAllocationType.html) — Allocation type

The `allocationType` parameter to the `pfnInternalAllocation` and `pfnInternalFree` functions **may** be one of the following values:

```c
// Provided by VK_VERSION_1_0
typedef enum VkInternalAllocationType {
    VK_INTERNAL_ALLOCATION_TYPE_EXECUTABLE = 0,
} VkInternalAllocationType;
```

## Description

- [VK\_INTERNAL\_ALLOCATION\_TYPE\_EXECUTABLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkInternalAllocationType.html) specifies that the allocation is intended for execution by the host.

## See Also

[PFN\_vkInternalAllocationNotification](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkInternalAllocationNotification.html), [PFN\_vkInternalFreeNotification](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkInternalFreeNotification.html), [VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html)
