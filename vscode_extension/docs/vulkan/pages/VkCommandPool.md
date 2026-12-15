[**VkCommandPool**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandPool.html) — Opaque handle to a command pool object

Command pools are opaque objects that command buffer memory is allocated from, and which allow the implementation to amortize the cost of resource creation across multiple command buffers. Command pools are externally synchronized, meaning that a command pool **must** not be used concurrently in multiple threads. That includes use via recording commands on any command buffers allocated from the pool, as well as operations that allocate, free, and reset command buffers or the pool itself.

Command pools are represented by `VkCommandPool` handles:

```c
// Provided by VK_VERSION_1_0
VK_DEFINE_NON_DISPATCHABLE_HANDLE(VkCommandPool)
```

## See Also

[VK\_DEFINE\_NON\_DISPATCHABLE\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_DEFINE_NON_DISPATCHABLE_HANDLE.html), [VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkCommandBufferAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferAllocateInfo.html), [vkCreateCommandPool](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateCommandPool.html), [vkDestroyCommandPool](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyCommandPool.html), [vkFreeCommandBuffers](https://docs.vulkan.org/refpages/latest/refpages/source/vkFreeCommandBuffers.html), [vkResetCommandPool](https://docs.vulkan.org/refpages/latest/refpages/source/vkResetCommandPool.html), [vkTrimCommandPool](https://docs.vulkan.org/refpages/latest/refpages/source/vkTrimCommandPool.html), [vkTrimCommandPool](https://docs.vulkan.org/refpages/latest/refpages/source/vkTrimCommandPool.html)
