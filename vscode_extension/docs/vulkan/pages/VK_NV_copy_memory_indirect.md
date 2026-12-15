[**VK_NV_copy_memory_indirect**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_copy_memory_indirect.html) — device extension

## Description

This extension adds support for performing copies between memory and image regions using indirect parameters that are read by the device from a buffer during execution. This functionality **may** be useful for performing copies where the copy parameters are not known during the command buffer creation time.

## New Commands

- [vkCmdCopyMemoryIndirectNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyMemoryIndirectNV.html)
- [vkCmdCopyMemoryToImageIndirectNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyMemoryToImageIndirectNV.html)

## New Structures

- [VkCopyMemoryIndirectCommandNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryIndirectCommandNV.html)
- [VkCopyMemoryToImageIndirectCommandNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryToImageIndirectCommandNV.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceCopyMemoryIndirectFeaturesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCopyMemoryIndirectFeaturesNV.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceCopyMemoryIndirectPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCopyMemoryIndirectPropertiesNV.html)

## New Enum Constants

- `VK_NV_COPY_MEMORY_INDIRECT_EXTENSION_NAME`
- `VK_NV_COPY_MEMORY_INDIRECT_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_COPY\_MEMORY\_INDIRECT\_FEATURES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_COPY\_MEMORY\_INDIRECT\_PROPERTIES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
