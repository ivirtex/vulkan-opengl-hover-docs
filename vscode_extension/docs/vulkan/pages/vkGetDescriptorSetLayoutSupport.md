[**vkGetDescriptorSetLayoutSupport**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDescriptorSetLayoutSupport.html) — Query whether a descriptor set layout can be created

To query information about whether a descriptor set layout **can** be created, call:

```c
// Provided by VK_VERSION_1_1
void vkGetDescriptorSetLayoutSupport(
    VkDevice device,
    const VkDescriptorSetLayoutCreateInfo* pCreateInfo,
    VkDescriptorSetLayoutSupport* pSupport);
```

```c
// Provided by VK_KHR_maintenance3
// Equivalent to vkGetDescriptorSetLayoutSupport
void vkGetDescriptorSetLayoutSupportKHR(
    VkDevice device,
    const VkDescriptorSetLayoutCreateInfo* pCreateInfo,
    VkDescriptorSetLayoutSupport* pSupport);
```

## Parameters

- `device` is the logical device that would create the descriptor set layout.
- `pCreateInfo` is a pointer to a [VkDescriptorSetLayoutCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutCreateInfo.html) structure specifying the state of the descriptor set layout object.
- `pSupport` is a pointer to a [VkDescriptorSetLayoutSupport](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutSupport.html) structure, in which information about support for the descriptor set layout object is returned.

## Description

Some implementations have limitations on what fits in a descriptor set which are not easily expressible in terms of existing limits like `maxDescriptorSet`\*, for example if all descriptor types share a limited space in memory but each descriptor is a different size or alignment. This command returns information about whether a descriptor set satisfies this limit. If the descriptor set layout satisfies the [VkPhysicalDeviceMaintenance3Properties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMaintenance3Properties.html)::`maxPerSetDescriptors` limit, this command is guaranteed to return [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) in [VkDescriptorSetLayoutSupport](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutSupport.html)::`supported`. If the descriptor set layout exceeds the [VkPhysicalDeviceMaintenance3Properties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMaintenance3Properties.html)::`maxPerSetDescriptors` limit, whether the descriptor set layout is supported is implementation-dependent and **may** depend on whether the descriptor sizes and alignments cause the layout to exceed an internal limit.

This command does not consider other limits such as `maxPerStageDescriptor`\*, and so a descriptor set layout that is supported according to this command **must** still satisfy the pipeline layout limits such as `maxPerStageDescriptor`* in order to be used in a pipeline layout.

> This is a `VkDevice` query rather than `VkPhysicalDevice` because the answer **may** depend on enabled features.

## See Also

[VK\_KHR\_maintenance3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance3.html), [VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VkDescriptorSetLayoutCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutCreateInfo.html), [VkDescriptorSetLayoutSupport](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutSupport.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
