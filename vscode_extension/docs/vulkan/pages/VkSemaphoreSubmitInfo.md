[**VkSemaphoreSubmitInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreSubmitInfo.html) — Structure specifying a semaphore signal or wait operation

The `VkSemaphoreSubmitInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_3
typedef struct VkSemaphoreSubmitInfo {
    VkStructureType sType;
    const void* pNext;
    VkSemaphore semaphore;
    uint64_t value;
    VkPipelineStageFlags2 stageMask;
    uint32_t deviceIndex;
} VkSemaphoreSubmitInfo;
```

```c
// Provided by VK_KHR_synchronization2
// Equivalent to VkSemaphoreSubmitInfo
typedef VkSemaphoreSubmitInfo VkSemaphoreSubmitInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `semaphore` is a [VkSemaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphore.html) affected by this operation.
- `value` is either the value used to signal `semaphore` or the value waited on by `semaphore`, if `semaphore` is a timeline semaphore. Otherwise it is ignored.
- `stageMask` is a [VkPipelineStageFlags2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlags2.html) mask of pipeline stages which limit the first synchronization scope of a semaphore signal operation, or second synchronization scope of a semaphore wait operation as described in the [semaphore wait operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-semaphores-waiting) and [semaphore signal operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-semaphores-signaling) sections of [the synchronization chapter](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization).
- `deviceIndex` is the index of the device within a device group that executes the semaphore wait or signal operation.

## Description

Whether this structure defines a semaphore wait or signal operation is defined by how it is used. The first [synchronization scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-scopes) of a [semaphore signal operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-semaphores-signaling) or the second synchronization scope of a [semaphore wait operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-semaphores-waiting) defined by this structure are limited to operations in stages indicated by `stageMask`.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreSubmitInfo.html#_description)

## See Also

[VK\_KHR\_synchronization2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_synchronization2.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkPipelineStageFlags2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlags2.html), [VkRenderPassStripeSubmitInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassStripeSubmitInfoARM.html), [VkSemaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphore.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkSubmitInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubmitInfo2.html)
