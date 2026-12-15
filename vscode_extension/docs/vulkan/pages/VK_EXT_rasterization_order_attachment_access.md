[**VK_EXT_rasterization_order_attachment_access**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_rasterization_order_attachment_access.html) — device extension

## Description

This extension extends the mechanism of input attachments to allow access to framebuffer attachments that are used both as input and as color or depth/stencil attachments from one fragment to the next, in rasterization order, without explicit synchronization.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceRasterizationOrderAttachmentAccessFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceRasterizationOrderAttachmentAccessFeaturesEXT.html)

## New Enums

- [VkPipelineColorBlendStateCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineColorBlendStateCreateFlagBits.html)
- [VkPipelineDepthStencilStateCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDepthStencilStateCreateFlagBits.html)

## New Enum Constants

- `VK_EXT_RASTERIZATION_ORDER_ATTACHMENT_ACCESS_EXTENSION_NAME`
- `VK_EXT_RASTERIZATION_ORDER_ATTACHMENT_ACCESS_SPEC_VERSION`
- Extending [VkPipelineColorBlendStateCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineColorBlendStateCreateFlagBits.html):

  - [VK\_PIPELINE\_COLOR\_BLEND\_STATE\_CREATE\_RASTERIZATION\_ORDER\_ATTACHMENT\_ACCESS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineColorBlendStateCreateFlagBits.html)
- Extending [VkPipelineDepthStencilStateCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDepthStencilStateCreateFlagBits.html):

  - [VK\_PIPELINE\_DEPTH\_STENCIL\_STATE\_CREATE\_RASTERIZATION\_ORDER\_ATTACHMENT\_DEPTH\_ACCESS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDepthStencilStateCreateFlagBits.html)
  - [VK\_PIPELINE\_DEPTH\_STENCIL\_STATE\_CREATE\_RASTERIZATION\_ORDER\_ATTACHMENT\_STENCIL\_ACCESS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDepthStencilStateCreateFlagBits.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_RASTERIZATION\_ORDER\_ATTACHMENT\_ACCESS\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
- Extending [VkSubpassDescriptionFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescriptionFlagBits.html):

  - [VK\_SUBPASS\_DESCRIPTION\_RASTERIZATION\_ORDER\_ATTACHMENT\_COLOR\_ACCESS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescriptionFlagBits.html)
  - [VK\_SUBPASS\_DESCRIPTION\_RASTERIZATION\_ORDER\_ATTACHMENT\_DEPTH\_ACCESS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescriptionFlagBits.html)
  - [VK\_SUBPASS\_DESCRIPTION\_RASTERIZATION\_ORDER\_ATTACHMENT\_STENCIL\_ACCESS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescriptionFlagBits.html)

## Examples

None.
