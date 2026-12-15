[**VK_NV_descriptor_pool_overallocation**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_descriptor_pool_overallocation.html) — device extension

## Description

There are scenarios where the application does not know ahead of time how many descriptor sets it may need to allocate from a descriptor pool, or how many descriptors of any of the descriptor types it may need to allocate from the descriptor pool.

This extension gives applications the ability to request the implementation allow more sets or descriptors to be allocated than initially specified at descriptor pool creation time, subject to available resources.

The [VK\_DESCRIPTOR\_POOL\_CREATE\_ALLOW\_OVERALLOCATION\_SETS\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolCreateFlagBits.html) flag lets the application allocate more than [VkDescriptorPoolCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolCreateInfo.html)::`maxSets` descriptor sets, and the [VK\_DESCRIPTOR\_POOL\_CREATE\_ALLOW\_OVERALLOCATION\_POOLS\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolCreateFlagBits.html) lets the application allocate more descriptors than initially specified by [VkDescriptorPoolSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolSize.html)::`descriptorCount` for any descriptor types.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceDescriptorPoolOverallocationFeaturesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDescriptorPoolOverallocationFeaturesNV.html)

## New Enum Constants

- `VK_NV_DESCRIPTOR_POOL_OVERALLOCATION_EXTENSION_NAME`
- `VK_NV_DESCRIPTOR_POOL_OVERALLOCATION_SPEC_VERSION`
- Extending [VkDescriptorPoolCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolCreateFlagBits.html):

  - [VK\_DESCRIPTOR\_POOL\_CREATE\_ALLOW\_OVERALLOCATION\_POOLS\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolCreateFlagBits.html)
  - [VK\_DESCRIPTOR\_POOL\_CREATE\_ALLOW\_OVERALLOCATION\_SETS\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolCreateFlagBits.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_DESCRIPTOR\_POOL\_OVERALLOCATION\_FEATURES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
