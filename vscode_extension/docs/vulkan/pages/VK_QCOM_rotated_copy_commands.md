[**VK_QCOM_rotated_copy_commands**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_rotated_copy_commands.html) — device extension

## Description

This extension extends adds an optional rotation transform to copy commands [vkCmdBlitImage2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBlitImage2KHR.html), [vkCmdCopyImageToBuffer2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyImageToBuffer2KHR.html) and [vkCmdCopyBufferToImage2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyBufferToImage2KHR.html). When copying between two resources, where one resource contains rotated content and the other does not, a rotated copy may be desired. This extension may be used in combination with VK\_QCOM\_render\_pass\_transform which adds rotated render passes.

This extension adds an extension structure to the commands [vkCmdBlitImage2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBlitImage2KHR.html), [vkCmdCopyImageToBuffer2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyImageToBuffer2KHR.html), and [vkCmdCopyBufferToImage2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyBufferToImage2KHR.html)

## New Structures

- Extending [VkBufferImageCopy2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferImageCopy2.html), [VkImageBlit2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageBlit2.html), [VkDeviceMemoryImageCopyKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryImageCopyKHR.html):

  - [VkCopyCommandTransformInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyCommandTransformInfoQCOM.html)

## New Enum Constants

- `VK_QCOM_ROTATED_COPY_COMMANDS_EXTENSION_NAME`
- `VK_QCOM_ROTATED_COPY_COMMANDS_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_COPY\_COMMAND\_TRANSFORM\_INFO\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
