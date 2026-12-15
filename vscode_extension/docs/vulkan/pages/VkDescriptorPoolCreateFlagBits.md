[**VkDescriptorPoolCreateFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolCreateFlagBits.html) — Bitmask specifying certain supported operations on a descriptor pool

Bits which **can** be set in [VkDescriptorPoolCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolCreateInfo.html)::`flags`, enabling operations on a descriptor pool, are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkDescriptorPoolCreateFlagBits {
    VK_DESCRIPTOR_POOL_CREATE_FREE_DESCRIPTOR_SET_BIT = 0x00000001,
  // Provided by VK_VERSION_1_2
    VK_DESCRIPTOR_POOL_CREATE_UPDATE_AFTER_BIND_BIT = 0x00000002,
  // Provided by VK_EXT_mutable_descriptor_type
    VK_DESCRIPTOR_POOL_CREATE_HOST_ONLY_BIT_EXT = 0x00000004,
  // Provided by VK_NV_descriptor_pool_overallocation
    VK_DESCRIPTOR_POOL_CREATE_ALLOW_OVERALLOCATION_SETS_BIT_NV = 0x00000008,
  // Provided by VK_NV_descriptor_pool_overallocation
    VK_DESCRIPTOR_POOL_CREATE_ALLOW_OVERALLOCATION_POOLS_BIT_NV = 0x00000010,
  // Provided by VK_EXT_descriptor_indexing
    VK_DESCRIPTOR_POOL_CREATE_UPDATE_AFTER_BIND_BIT_EXT = VK_DESCRIPTOR_POOL_CREATE_UPDATE_AFTER_BIND_BIT,
  // Provided by VK_VALVE_mutable_descriptor_type
    VK_DESCRIPTOR_POOL_CREATE_HOST_ONLY_BIT_VALVE = VK_DESCRIPTOR_POOL_CREATE_HOST_ONLY_BIT_EXT,
} VkDescriptorPoolCreateFlagBits;
```

## Description

- [VK\_DESCRIPTOR\_POOL\_CREATE\_FREE\_DESCRIPTOR\_SET\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolCreateFlagBits.html) specifies that descriptor sets **can** return their individual allocations to the pool, i.e. all of [vkAllocateDescriptorSets](https://docs.vulkan.org/refpages/latest/refpages/source/vkAllocateDescriptorSets.html), [vkFreeDescriptorSets](https://docs.vulkan.org/refpages/latest/refpages/source/vkFreeDescriptorSets.html), and [vkResetDescriptorPool](https://docs.vulkan.org/refpages/latest/refpages/source/vkResetDescriptorPool.html) are allowed. Otherwise, descriptor sets allocated from the pool **must** not be individually freed back to the pool, i.e. only [vkAllocateDescriptorSets](https://docs.vulkan.org/refpages/latest/refpages/source/vkAllocateDescriptorSets.html) and [vkResetDescriptorPool](https://docs.vulkan.org/refpages/latest/refpages/source/vkResetDescriptorPool.html) are allowed.
- [VK\_DESCRIPTOR\_POOL\_CREATE\_UPDATE\_AFTER\_BIND\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolCreateFlagBits.html) specifies that descriptor sets allocated from this pool **can** include bindings with the [VK\_DESCRIPTOR\_BINDING\_UPDATE\_AFTER\_BIND\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorBindingFlagBitsEXT.html) bit set. It is valid to allocate descriptor sets that have bindings that do not set the [VK\_DESCRIPTOR\_BINDING\_UPDATE\_AFTER\_BIND\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorBindingFlagBitsEXT.html) bit from a pool that has [VK\_DESCRIPTOR\_POOL\_CREATE\_UPDATE\_AFTER\_BIND\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolCreateFlagBits.html) set.
- [VK\_DESCRIPTOR\_POOL\_CREATE\_HOST\_ONLY\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolCreateFlagBits.html) specifies that this descriptor pool and the descriptor sets allocated from it reside entirely in host memory and cannot be bound. Similar to descriptor sets allocated without this flag, applications **can** copy-from and copy-to descriptor sets allocated from this descriptor pool. Descriptor sets allocated from this pool are partially exempt from the external synchronization requirement in [vkUpdateDescriptorSetWithTemplateKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkUpdateDescriptorSetWithTemplateKHR.html) and [vkUpdateDescriptorSets](https://docs.vulkan.org/refpages/latest/refpages/source/vkUpdateDescriptorSets.html). Descriptor sets and their descriptors can be updated concurrently in different threads, though the same descriptor **must** not be updated concurrently by two threads.
- [VK\_DESCRIPTOR\_POOL\_CREATE\_ALLOW\_OVERALLOCATION\_SETS\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolCreateFlagBits.html) specifies that the implementation should allow the application to allocate more than [VkDescriptorPoolCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolCreateInfo.html)::`maxSets` descriptor set objects from the descriptor pool as available resources allow. The implementation **may** use the `maxSets` value to allocate the initial available sets, but using zero is permitted.
- [VK\_DESCRIPTOR\_POOL\_CREATE\_ALLOW\_OVERALLOCATION\_POOLS\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolCreateFlagBits.html) specifies that the implementation should allow the application to allocate more descriptors from the pool than was specified by the [VkDescriptorPoolSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolSize.html)::`descriptorCount` for any descriptor type as specified by [VkDescriptorPoolCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolCreateInfo.html)::`poolSizeCount` and [VkDescriptorPoolCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolCreateInfo.html)::`pPoolSizes`, as available resources allow. The implementation **may** use the `descriptorCount` for each descriptor type to allocate the initial pool, but the application is allowed to set the `poolSizeCount` to zero, or any of the `descriptorCount` values in the `pPoolSizes` array to zero.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDescriptorPoolCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolCreateFlags.html)
