[**VkSemaphoreWaitInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreWaitInfo.html) — Structure containing information about the semaphore wait condition

The `VkSemaphoreWaitInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_2
typedef struct VkSemaphoreWaitInfo {
    VkStructureType sType;
    const void* pNext;
    VkSemaphoreWaitFlags flags;
    uint32_t semaphoreCount;
    const VkSemaphore* pSemaphores;
    const uint64_t* pValues;
} VkSemaphoreWaitInfo;
```

```c
// Provided by VK_KHR_timeline_semaphore
// Equivalent to VkSemaphoreWaitInfo
typedef VkSemaphoreWaitInfo VkSemaphoreWaitInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkSemaphoreWaitFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreWaitFlagBits.html) specifying additional parameters for the semaphore wait operation.
- `semaphoreCount` is the number of semaphores to wait on.
- `pSemaphores` is a pointer to an array of `semaphoreCount` semaphore handles to wait on.
- `pValues` is a pointer to an array of `semaphoreCount` timeline semaphore values.

### Valid Usage

- All of the elements of `pSemaphores` **must** reference a semaphore that was created with a [VkSemaphoreType](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreType.html) of [VK\_SEMAPHORE\_TYPE\_TIMELINE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreTypeKHR.html)

## See Also

[VK\_KHR\_timeline\_semaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_timeline_semaphore.html), [VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VkSemaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphore.html), [VkSemaphoreWaitFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreWaitFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkWaitSemaphores](https://docs.vulkan.org/refpages/latest/refpages/source/vkWaitSemaphores.html), [vkWaitSemaphores](https://docs.vulkan.org/refpages/latest/refpages/source/vkWaitSemaphores.html)
