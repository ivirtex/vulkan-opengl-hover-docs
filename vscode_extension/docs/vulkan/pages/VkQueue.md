[**VkQueue**](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueue.html) — Opaque handle to a queue object

Creating a logical device also creates the queues associated with that device. The queues to create are described by a set of [VkDeviceQueueCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueCreateInfo.html) structures that are passed to [vkCreateDevice](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateDevice.html) in `pQueueCreateInfos`. Queues **cannot** be independently destroyed, and are instead destroyed with the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) that they were created from.

Queues are represented by `VkQueue` handles:

```c
// Provided by VK_VERSION_1_0
VK_DEFINE_HANDLE(VkQueue)
```
