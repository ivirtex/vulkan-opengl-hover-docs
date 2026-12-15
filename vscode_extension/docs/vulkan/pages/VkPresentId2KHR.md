[**VkPresentId2KHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentId2KHR.html) — The list of presentation identifiers

The `VkPresentId2KHR` structure is defined as:

```c
// Provided by VK_KHR_present_id2
typedef struct VkPresentId2KHR {
    VkStructureType sType;
    const void* pNext;
    uint32_t swapchainCount;
    const uint64_t* pPresentIds;
} VkPresentId2KHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `swapchainCount` is the number of swapchains being presented to the [vkQueuePresentKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueuePresentKHR.html) command.
- `pPresentIds` is `NULL` or a pointer to an array of uint64\_t with `swapchainCount` entries. If not `NULL`, each non-zero value in `pPresentIds` specifies the present id to be associated with the presentation of the swapchain with the same index in the [vkQueuePresentKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueuePresentKHR.html) call.

## Description

For applications to be able to reference specific presentation events queued by a call to [vkQueuePresentKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueuePresentKHR.html), an identifier needs to be associated with them.

When the [VkSurfaceCapabilitiesPresentId2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilitiesPresentId2KHR.html) surface capability is present for a surface, applications **can** include the `VkPresentId2KHR` structure in the `pNext` chain of the [VkPresentInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentInfoKHR.html) structure to associate an identifier with each presentation request. The `pPresentIds` provides an identifier for the swapchain present at the corresponding index in [VkPresentInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentInfoKHR.html)’s `pSwapchains` array.

If this presentId is non-zero, then the application **can** later use this value to refer to that image presentation. A value of zero indicates that this presentation has no associated presentId. A non-zero presentId **must** be greater than any non-zero presentId passed previously by the application for the same swapchain.

If a non-zero presentId was provided, this may be used with [vkWaitForPresent2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkWaitForPresent2KHR.html) for the application to synchronize against the presentation engine’s processing of the presentation request.

> The ID namespace used by this extension **must** be shared with other extensions that allow the application to provide a 64-bit monotonically increasing presentation ID, such as the original VK\_KHR\_present\_id.
>
> This is to allow existing extensions that depend on VK\_KHR\_present\_id to use VK\_KHR\_present\_id2 provided IDs without change, as well as to simplify writing future extensions that require application provided presentation IDs.

### Valid Usage

- `swapchainCount` **must** be the same value as [VkPresentInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentInfoKHR.html)::`swapchainCount`, where this `VkPresentId2KHR` is in the `pNext` chain of the [VkPresentInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentInfoKHR.html) structure
- Each non-zero entry in `pPresentIds` **must** be greater than all previously submitted present ids for the associated swapchain in [VkPresentInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentInfoKHR.html)::`pSwapchains`
- The swapchain **must** have been created with [VK\_SWAPCHAIN\_CREATE\_PRESENT\_ID\_2\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateFlagBitsKHR.html) bit set in the [VkSwapchainCreateFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateFlagBitsKHR.html) field

## See Also

[VK\_KHR\_present\_id2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_present_id2.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
