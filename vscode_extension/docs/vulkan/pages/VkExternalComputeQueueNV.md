[**VkExternalComputeQueueNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalComputeQueueNV.html) — Opaque handle to an external compute queue

External compute queues are used to join compatible external APIs to a `VkDevice`, allowing workloads submitted through these external APIs to be executed simultaneously to workloads submitted through Vulkan.

External compute queues are represented by `VkExternalComputeQueueNV` handles:

```c
// Provided by VK_NV_external_compute_queue
VK_DEFINE_HANDLE(VkExternalComputeQueueNV)
```

## See Also

[VK\_DEFINE\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_DEFINE_HANDLE.html), [VK\_NV\_external\_compute\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_external_compute_queue.html), [vkCreateExternalComputeQueueNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateExternalComputeQueueNV.html), [vkDestroyExternalComputeQueueNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyExternalComputeQueueNV.html), [vkGetExternalComputeQueueDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetExternalComputeQueueDataNV.html)
