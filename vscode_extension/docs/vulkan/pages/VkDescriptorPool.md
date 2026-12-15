[**VkDescriptorPool**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPool.html) — Opaque handle to a descriptor pool object

A *descriptor pool* maintains a pool of descriptors, from which descriptor sets are allocated. Descriptor pools are externally synchronized, meaning that the application **must** not allocate and/or free descriptor sets from the same pool in multiple threads simultaneously.

Descriptor pools are represented by `VkDescriptorPool` handles:

```c
// Provided by VK_VERSION_1_0
VK_DEFINE_NON_DISPATCHABLE_HANDLE(VkDescriptorPool)
```

## See Also

[VK\_DEFINE\_NON\_DISPATCHABLE\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_DEFINE_NON_DISPATCHABLE_HANDLE.html), [VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDescriptorSetAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetAllocateInfo.html), [vkCreateDescriptorPool](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateDescriptorPool.html), [vkDestroyDescriptorPool](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyDescriptorPool.html), [vkFreeDescriptorSets](https://docs.vulkan.org/refpages/latest/refpages/source/vkFreeDescriptorSets.html), [vkResetDescriptorPool](https://docs.vulkan.org/refpages/latest/refpages/source/vkResetDescriptorPool.html)
