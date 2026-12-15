[**VK_KHR_create_renderpass2**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_create_renderpass2.html) — device extension

## Description

This extension provides a new command to create render passes in a way that can be easily extended by other extensions through the substructures of render pass creation. The Vulkan 1.0 render pass creation sub-structures do not include `sType`/`pNext` members. Additionally, the render pass begin/next/end commands have been augmented with new extensible structures for passing additional subpass information.

The [VkRenderPassMultiviewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassMultiviewCreateInfo.html) and [VkInputAttachmentAspectReference](https://docs.vulkan.org/refpages/latest/refpages/source/VkInputAttachmentAspectReference.html) structures that extended the original [VkRenderPassCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateInfo.html) are not accepted into the new creation functions, and instead their parameters are folded into this extension as follows:

- Elements of [VkRenderPassMultiviewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassMultiviewCreateInfo.html)::`pViewMasks` are now specified in [VkSubpassDescription2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescription2KHR.html)::`viewMask`.
- Elements of [VkRenderPassMultiviewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassMultiviewCreateInfo.html)::`pViewOffsets` are now specified in [VkSubpassDependency2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDependency2KHR.html)::`viewOffset`.
- [VkRenderPassMultiviewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassMultiviewCreateInfo.html)::`correlationMaskCount` and [VkRenderPassMultiviewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassMultiviewCreateInfo.html)::`pCorrelationMasks` are directly specified in [VkRenderPassCreateInfo2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateInfo2KHR.html).
- [VkInputAttachmentAspectReference](https://docs.vulkan.org/refpages/latest/refpages/source/VkInputAttachmentAspectReference.html)::`aspectMask` is now specified in the relevant input attachment reference in [VkAttachmentReference2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentReference2KHR.html)::`aspectMask`

The details of these mappings are explained fully in the new structures.

## Promotion to Vulkan 1.2

All functionality in this extension is included in core Vulkan 1.2, with the KHR suffix omitted. The original type, enum, and command names are still available as aliases of the core functionality.

## New Commands

- [vkCmdBeginRenderPass2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginRenderPass2KHR.html)
- [vkCmdEndRenderPass2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndRenderPass2KHR.html)
- [vkCmdNextSubpass2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdNextSubpass2KHR.html)
- [vkCreateRenderPass2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateRenderPass2KHR.html)

## New Structures

- [VkAttachmentDescription2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentDescription2KHR.html)
- [VkAttachmentReference2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentReference2KHR.html)
- [VkRenderPassCreateInfo2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateInfo2KHR.html)
- [VkSubpassBeginInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassBeginInfoKHR.html)
- [VkSubpassDependency2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDependency2KHR.html)
- [VkSubpassDescription2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescription2KHR.html)
- [VkSubpassEndInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassEndInfoKHR.html)

## New Enum Constants

- `VK_KHR_CREATE_RENDERPASS_2_EXTENSION_NAME`
- `VK_KHR_CREATE_RENDERPASS_2_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_ATTACHMENT\_DESCRIPTION\_2\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_ATTACHMENT\_REFERENCE\_2\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_RENDER\_PASS\_CREATE\_INFO\_2\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SUBPASS\_BEGIN\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SUBPASS\_DEPENDENCY\_2\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SUBPASS\_DESCRIPTION\_2\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SUBPASS\_END\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
