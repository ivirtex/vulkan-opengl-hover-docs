[**VK_KHR_maintenance9**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance9.html) — device extension

## Description

[VK\_KHR\_maintenance9](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance9.html) adds a collection of minor features, none of which would warrant an entire extension of their own.

The new features are as follows:

- Support VkDevice with no queues. These can be used as effectively an offline compiler to prepopulate pipeline caches, without expensive queue creation or internal memory allocations.
- Allow `vkCmdSetEvent2` to not provide a dependency, providing `vkCmdSetEvent`-style usage using enums from `VK_KHR_synchronization2`
- Add a [VkQueryPoolCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolCreateFlagBits.html)::[VK\_QUERY\_POOL\_CREATE\_RESET\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolCreateFlagBits.html) flag to create a query pool with all queries initialized to the reset state.
- Allow any integer bit width for specific bit-wise operations.
- Add a property to enable sparse support with `VK_EXT_image_2d_view_of_3d`.
- Add a property to indicate the implementation will return (0,0,0,0) or (0,0,0,1) to vertex shaders that read unassigned attributes.
- The effects of image memory barriers and image layout transitions on 3D images created with VK\_IMAGE\_CREATE\_2D\_ARRAY\_COMPATIBLE\_BIT are scoped to the slices specified by the user-provided VkImageSubresourceRange.
- Queue family ownership transfers are no longer required for buffers and linear images, and a new physical device queue family property is exposed to indicate whether queue family ownership transfers are required for optimal images.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceMaintenance9FeaturesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMaintenance9FeaturesKHR.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceMaintenance9PropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMaintenance9PropertiesKHR.html)
- Extending [VkQueueFamilyProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyProperties2.html):

  - [VkQueueFamilyOwnershipTransferPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyOwnershipTransferPropertiesKHR.html)

## New Enums

- [VkDefaultVertexAttributeValueKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDefaultVertexAttributeValueKHR.html)

## New Enum Constants

- `VK_KHR_MAINTENANCE_9_EXTENSION_NAME`
- `VK_KHR_MAINTENANCE_9_SPEC_VERSION`
- Extending [VkDependencyFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkDependencyFlagBits.html):

  - [VK\_DEPENDENCY\_ASYMMETRIC\_EVENT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDependencyFlagBits.html)
- Extending [VkQueryPoolCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolCreateFlagBits.html):

  - [VK\_QUERY\_POOL\_CREATE\_RESET\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolCreateFlagBits.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_MAINTENANCE\_9\_FEATURES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_MAINTENANCE\_9\_PROPERTIES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_QUEUE\_FAMILY\_OWNERSHIP\_TRANSFER\_PROPERTIES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
