[**VkAllocationCallbacks**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html) — Structure containing callback function pointers for memory allocation

Allocators are provided by the application as a pointer to a `VkAllocationCallbacks` structure:

```c
// Provided by VK_VERSION_1_0
typedef struct VkAllocationCallbacks {
    void* pUserData;
    PFN_vkAllocationFunction pfnAllocation;
    PFN_vkReallocationFunction pfnReallocation;
    PFN_vkFreeFunction pfnFree;
    PFN_vkInternalAllocationNotification pfnInternalAllocation;
    PFN_vkInternalFreeNotification pfnInternalFree;
} VkAllocationCallbacks;
```

## Description

- `pUserData` is `NULL` or an application-defined user data pointer to be interpreted by the implementation of the callbacks. When any of the callbacks in `VkAllocationCallbacks` are called, the Vulkan implementation will pass this value as the first parameter to the callback. This value **can** vary each time an allocator is passed into a command, even when the same object takes an allocator in multiple commands.
- `pfnAllocation` is a [PFN\_vkAllocationFunction](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkAllocationFunction.html) pointer to an application-defined memory allocation function.
- `pfnReallocation` is a [PFN\_vkReallocationFunction](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkReallocationFunction.html) pointer to an application-defined memory reallocation function.
- `pfnFree` is a [PFN\_vkFreeFunction](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkFreeFunction.html) pointer to an application-defined memory free function.
- `pfnInternalAllocation` is a [PFN\_vkInternalAllocationNotification](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkInternalAllocationNotification.html) pointer to an application-defined function that is called by the implementation when the implementation makes internal allocations.
- `pfnInternalFree` is a [PFN\_vkInternalFreeNotification](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkInternalFreeNotification.html) pointer to an application-defined function that is called by the implementation when the implementation frees internal allocations.

### Valid Usage

- `pfnAllocation` **must** be a valid pointer to a valid application-defined [PFN\_vkAllocationFunction](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkAllocationFunction.html)
- `pfnReallocation` **must** be a valid pointer to a valid application-defined [PFN\_vkReallocationFunction](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkReallocationFunction.html)
- `pfnFree` **must** be a valid pointer to a valid application-defined [PFN\_vkFreeFunction](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkFreeFunction.html)
- If either of `pfnInternalAllocation` or `pfnInternalFree` is not `NULL`, both **must** be valid callbacks
