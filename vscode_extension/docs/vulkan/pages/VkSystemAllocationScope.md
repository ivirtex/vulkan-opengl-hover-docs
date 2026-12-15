[**VkSystemAllocationScope**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSystemAllocationScope.html) — Allocation scope

Each allocation has an *allocation scope* defining its lifetime and which object it is associated with. Possible values passed to the `allocationScope` parameter of the callback functions specified by [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), indicating the allocation scope, are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkSystemAllocationScope {
    VK_SYSTEM_ALLOCATION_SCOPE_COMMAND = 0,
    VK_SYSTEM_ALLOCATION_SCOPE_OBJECT = 1,
    VK_SYSTEM_ALLOCATION_SCOPE_CACHE = 2,
    VK_SYSTEM_ALLOCATION_SCOPE_DEVICE = 3,
    VK_SYSTEM_ALLOCATION_SCOPE_INSTANCE = 4,
} VkSystemAllocationScope;
```

## Description

- [VK\_SYSTEM\_ALLOCATION\_SCOPE\_COMMAND](https://docs.vulkan.org/refpages/latest/refpages/source/VkSystemAllocationScope.html) specifies that the allocation is scoped to the duration of the Vulkan command.
- [VK\_SYSTEM\_ALLOCATION\_SCOPE\_OBJECT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSystemAllocationScope.html) specifies that the allocation is scoped to the lifetime of the Vulkan object that is being created or used.
- [VK\_SYSTEM\_ALLOCATION\_SCOPE\_CACHE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSystemAllocationScope.html) specifies that the allocation is scoped to the lifetime of a `VkPipelineCache` or `VkValidationCacheEXT` object.
- [VK\_SYSTEM\_ALLOCATION\_SCOPE\_DEVICE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSystemAllocationScope.html) specifies that the allocation is scoped to the lifetime of the Vulkan device.
- [VK\_SYSTEM\_ALLOCATION\_SCOPE\_INSTANCE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSystemAllocationScope.html) specifies that the allocation is scoped to the lifetime of the Vulkan instance.

Most Vulkan commands operate on a single object, or there is a sole object that is being created or manipulated. When an allocation uses an allocation scope of [VK\_SYSTEM\_ALLOCATION\_SCOPE\_OBJECT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSystemAllocationScope.html) or [VK\_SYSTEM\_ALLOCATION\_SCOPE\_CACHE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSystemAllocationScope.html), the allocation is scoped to the object being created or manipulated.

When an implementation requires host memory, it will make callbacks to the application using the most specific allocator and allocation scope available:

- If an allocation is scoped to the duration of a command, the allocator will use the [VK\_SYSTEM\_ALLOCATION\_SCOPE\_COMMAND](https://docs.vulkan.org/refpages/latest/refpages/source/VkSystemAllocationScope.html) allocation scope. The most specific allocator available is used: if the object being created or manipulated has an allocator, that object’s allocator will be used, else if the parent `VkDevice` has an allocator it will be used, else if the parent `VkInstance` has an allocator it will be used. Else,
- If an allocation is associated with a `VkValidationCacheEXT` or `VkPipelineCache` object, the allocator will use the [VK\_SYSTEM\_ALLOCATION\_SCOPE\_CACHE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSystemAllocationScope.html) allocation scope. The most specific allocator available is used (cache, else device, else instance). Else,
- If an allocation is scoped to the lifetime of an object, that object is being created or manipulated by the command, and that object’s type is not `VkDevice` or `VkInstance`, the allocator will use an allocation scope of [VK\_SYSTEM\_ALLOCATION\_SCOPE\_OBJECT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSystemAllocationScope.html). The most specific allocator available is used (object, else device, else instance). Else,
- If an allocation is scoped to the lifetime of a device, the allocator will use an allocation scope of [VK\_SYSTEM\_ALLOCATION\_SCOPE\_DEVICE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSystemAllocationScope.html). The most specific allocator available is used (device, else instance). Else,
- If the allocation is scoped to the lifetime of an instance and the instance has an allocator, its allocator will be used with an allocation scope of [VK\_SYSTEM\_ALLOCATION\_SCOPE\_INSTANCE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSystemAllocationScope.html).
- Otherwise an implementation will allocate memory through an alternative mechanism that is unspecified.

## See Also

[PFN\_vkAllocationFunction](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkAllocationFunction.html), [PFN\_vkInternalAllocationNotification](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkInternalAllocationNotification.html), [PFN\_vkInternalFreeNotification](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkInternalFreeNotification.html), [PFN\_vkReallocationFunction](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkReallocationFunction.html), [VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html)
