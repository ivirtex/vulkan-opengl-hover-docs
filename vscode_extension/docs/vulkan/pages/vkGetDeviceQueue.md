[**vkGetDeviceQueue**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceQueue.html) — Get a queue handle from a device

To retrieve a handle to a [VkQueue](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueue.html) object, call:

```c
// Provided by VK_VERSION_1_0
void vkGetDeviceQueue(
    VkDevice device,
    uint32_t queueFamilyIndex,
    uint32_t queueIndex,
    VkQueue* pQueue);
```

## Parameters

- `device` is the logical device that owns the queue.
- `queueFamilyIndex` is the index of the queue family to which the queue belongs.
- `queueIndex` is the index within this queue family of the queue to retrieve.
- `pQueue` is a pointer to a [VkQueue](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueue.html) object that will be filled with the handle for the requested queue.

## Description

`vkGetDeviceQueue` **must** only be used to get queues that were created with the `flags` parameter of [VkDeviceQueueCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueCreateInfo.html) set to zero. To get queues that were created with a non-zero `flags` parameter use [vkGetDeviceQueue2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceQueue2.html).

### Valid Usage

- `queueFamilyIndex` **must** be one of the queue family indices specified when `device` was created, via the [VkDeviceQueueCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueCreateInfo.html) structure
- `queueIndex` **must** be less than the value of [VkDeviceQueueCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueCreateInfo.html)::`queueCount` for the queue family indicated by `queueFamilyIndex` when `device` was created
- [VkDeviceQueueCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueCreateInfo.html)::`flags` **must** have been zero when `device` was created

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkQueue](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueue.html)
