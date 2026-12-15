[**VkSemaphoreSignalInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreSignalInfo.html) — Structure containing information about a semaphore signal operation

The `VkSemaphoreSignalInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_2
typedef struct VkSemaphoreSignalInfo {
    VkStructureType sType;
    const void* pNext;
    VkSemaphore semaphore;
    uint64_t value;
} VkSemaphoreSignalInfo;
```

```c
// Provided by VK_KHR_timeline_semaphore
// Equivalent to VkSemaphoreSignalInfo
typedef VkSemaphoreSignalInfo VkSemaphoreSignalInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `semaphore` is the handle of the semaphore to signal.
- `value` is the value to signal.

### Valid Usage

- `semaphore` **must** have been created with a [VkSemaphoreType](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreType.html) of [VK\_SEMAPHORE\_TYPE\_TIMELINE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreTypeKHR.html)
- `value` **must** have a value greater than the current value of the semaphore
- `value` **must** be less than the value of any pending semaphore signal operations
- `value` **must** have a value which does not differ from the current value of the semaphore or the value of any outstanding semaphore wait or signal operation on `semaphore` by more than [`maxTimelineSemaphoreValueDifference`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxTimelineSemaphoreValueDifference)

## See Also

[VK\_KHR\_timeline\_semaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_timeline_semaphore.html), [VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VkSemaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphore.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkSignalSemaphore](https://docs.vulkan.org/refpages/latest/refpages/source/vkSignalSemaphore.html), [vkSignalSemaphore](https://docs.vulkan.org/refpages/latest/refpages/source/vkSignalSemaphore.html)
