[**VK_ARM_rasterization_order_attachment_access**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_rasterization_order_attachment_access.html) — device extension

## Description

Render passes, and specifically subpass dependencies, enable much of the same functionality as the framebuffer fetch and pixel local storage extensions did for OpenGL ES. But certain techniques such as programmable blending are awkward or impractical to implement with these alone, in part because a self-dependency is required every time a fragment will read a value at a given sample coordinate.

This extension extends the mechanism of input attachments to allow access to framebuffer attachments when used as both input and color, or depth/stencil, attachments from one fragment to the next, in rasterization order, without explicit synchronization.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceRasterizationOrderAttachmentAccessFeaturesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceRasterizationOrderAttachmentAccessFeaturesARM.html)

## New Enum Constants

- `VK_ARM_RASTERIZATION_ORDER_ATTACHMENT_ACCESS_EXTENSION_NAME`
- `VK_ARM_RASTERIZATION_ORDER_ATTACHMENT_ACCESS_SPEC_VERSION`
- Extending [VkPipelineColorBlendStateCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineColorBlendStateCreateFlagBits.html):

  - [VK\_PIPELINE\_COLOR\_BLEND\_STATE\_CREATE\_RASTERIZATION\_ORDER\_ATTACHMENT\_ACCESS\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineColorBlendStateCreateFlagBits.html)
- Extending [VkPipelineDepthStencilStateCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDepthStencilStateCreateFlagBits.html):

  - [VK\_PIPELINE\_DEPTH\_STENCIL\_STATE\_CREATE\_RASTERIZATION\_ORDER\_ATTACHMENT\_DEPTH\_ACCESS\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDepthStencilStateCreateFlagBits.html)
  - [VK\_PIPELINE\_DEPTH\_STENCIL\_STATE\_CREATE\_RASTERIZATION\_ORDER\_ATTACHMENT\_STENCIL\_ACCESS\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDepthStencilStateCreateFlagBits.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_RASTERIZATION\_ORDER\_ATTACHMENT\_ACCESS\_FEATURES\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
- Extending [VkSubpassDescriptionFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescriptionFlagBits.html):

  - [VK\_SUBPASS\_DESCRIPTION\_RASTERIZATION\_ORDER\_ATTACHMENT\_COLOR\_ACCESS\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescriptionFlagBits.html)
  - [VK\_SUBPASS\_DESCRIPTION\_RASTERIZATION\_ORDER\_ATTACHMENT\_DEPTH\_ACCESS\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescriptionFlagBits.html)
  - [VK\_SUBPASS\_DESCRIPTION\_RASTERIZATION\_ORDER\_ATTACHMENT\_STENCIL\_ACCESS\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescriptionFlagBits.html)

## Examples

None.
