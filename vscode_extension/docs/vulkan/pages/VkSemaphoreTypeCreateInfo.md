[**VkSemaphoreTypeCreateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreTypeCreateInfo.html) — Structure specifying the type of a newly created semaphore

The `VkSemaphoreTypeCreateInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_2
typedef struct VkSemaphoreTypeCreateInfo {
    VkStructureType sType;
    const void* pNext;
    VkSemaphoreType semaphoreType;
    uint64_t initialValue;
} VkSemaphoreTypeCreateInfo;
```

```c
// Provided by VK_KHR_timeline_semaphore
// Equivalent to VkSemaphoreTypeCreateInfo
typedef VkSemaphoreTypeCreateInfo VkSemaphoreTypeCreateInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `semaphoreType` is a [VkSemaphoreType](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreType.html) value specifying the type of the semaphore.
- `initialValue` is the initial payload value if `semaphoreType` is [VK\_SEMAPHORE\_TYPE\_TIMELINE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreTypeKHR.html).

## Description

To create a semaphore of a specific type, add a `VkSemaphoreTypeCreateInfo` structure to the [VkSemaphoreCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreCreateInfo.html)::`pNext` chain.

If no `VkSemaphoreTypeCreateInfo` structure is included in the `pNext` chain of [VkSemaphoreCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreCreateInfo.html), then the created semaphore will have a default [VkSemaphoreType](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreType.html) of [VK\_SEMAPHORE\_TYPE\_BINARY](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreTypeKHR.html).

### Valid Usage

- If the [`timelineSemaphore`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-timelineSemaphore) feature is not enabled, `semaphoreType` **must** not equal [VK\_SEMAPHORE\_TYPE\_TIMELINE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreTypeKHR.html)
- If `semaphoreType` is [VK\_SEMAPHORE\_TYPE\_BINARY](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreTypeKHR.html), `initialValue` **must** be zero

## See Also

[VK\_KHR\_timeline\_semaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_timeline_semaphore.html), [VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VkSemaphoreType](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreType.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
