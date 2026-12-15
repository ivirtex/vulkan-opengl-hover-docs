[**vkGetDeviceQueue2**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceQueue2.html) — Get a queue handle from a device

To retrieve a handle to a [VkQueue](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueue.html) object with specific [VkDeviceQueueCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueCreateFlags.html) creation flags, call:

```c
// Provided by VK_VERSION_1_1
void vkGetDeviceQueue2(
    VkDevice device,
    const VkDeviceQueueInfo2* pQueueInfo,
    VkQueue* pQueue);
```

## Parameters

- `device` is the logical device that owns the queue.
- `pQueueInfo` is a pointer to a [VkDeviceQueueInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueInfo2.html) structure, describing parameters of the device queue to be retrieved.
- `pQueue` is a pointer to a [VkQueue](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueue.html) object that will be filled with the handle for the requested queue.

## See Also

[VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkDeviceQueueInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueInfo2.html), [VkQueue](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueue.html)
