[**VK_EXT_nested_command_buffer**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_nested_command_buffer.html) — device extension

## Description

With core Vulkan it is not legal to call [vkCmdExecuteCommands](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdExecuteCommands.html) when recording a secondary command buffer. This extension relaxes that restriction, allowing secondary command buffers to execute other secondary command buffers.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceNestedCommandBufferFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceNestedCommandBufferFeaturesEXT.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceNestedCommandBufferPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceNestedCommandBufferPropertiesEXT.html)

## New Enum Constants

- `VK_EXT_NESTED_COMMAND_BUFFER_EXTENSION_NAME`
- `VK_EXT_NESTED_COMMAND_BUFFER_SPEC_VERSION`
- Extending [VkRenderingFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBits.html):

  - [VK\_RENDERING\_CONTENTS\_INLINE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_NESTED\_COMMAND\_BUFFER\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_NESTED\_COMMAND\_BUFFER\_PROPERTIES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
- Extending [VkSubpassContents](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassContents.html):

  - [VK\_SUBPASS\_CONTENTS\_INLINE\_AND\_SECONDARY\_COMMAND\_BUFFERS\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassContents.html)
