[**VK_EXT_multisampled_render_to_single_sampled**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_multisampled_render_to_single_sampled.html) — device extension

## Description

With careful usage of resolve attachments, multisampled image memory allocated with [VK\_MEMORY\_PROPERTY\_LAZILY\_ALLOCATED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html), `loadOp` not equal to [VK\_ATTACHMENT\_LOAD\_OP\_LOAD](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentLoadOp.html) and `storeOp` not equal to [VK\_ATTACHMENT\_STORE\_OP\_STORE](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentStoreOp.html), a Vulkan application is able to efficiently perform multisampled rendering without incurring any additional memory penalty on some implementations.

Under certain circumstances however, the application may not be able to complete its multisampled rendering within a single render pass; for example if it does partial rasterization from frame to frame, blending on an image from a previous frame, or in emulation of GL\_EXT\_multisampled\_render\_to\_texture. In such cases, the application can use an initial subpass to effectively load single-sampled data from the next subpass’s resolve attachment and fill in the multisampled attachment which otherwise uses `loadOp` equal to [VK\_ATTACHMENT\_LOAD\_OP\_DONT\_CARE](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentLoadOp.html). However, this is not always possible (for example for stencil in the absence of VK\_EXT\_shader\_stencil\_export) and has multiple drawbacks.

Some implementations are able to perform said operation efficiently in hardware, effectively loading a multisampled attachment from the contents of a single sampled one. Together with the ability to perform a resolve operation at the end of a subpass, these implementations are able to perform multisampled rendering on single-sampled attachments with no extra memory or bandwidth overhead. This extension exposes this capability by allowing a framebuffer and render pass to include single-sampled attachments while rendering is done with a specified number of samples.

## New Structures

- Extending [VkFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatProperties2.html):

  - [VkSubpassResolvePerformanceQueryEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassResolvePerformanceQueryEXT.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceMultisampledRenderToSingleSampledFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMultisampledRenderToSingleSampledFeaturesEXT.html)
- Extending [VkSubpassDescription2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescription2.html), [VkRenderingInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingInfo.html):

  - [VkMultisampledRenderToSingleSampledInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMultisampledRenderToSingleSampledInfoEXT.html)

## New Enum Constants

- `VK_EXT_MULTISAMPLED_RENDER_TO_SINGLE_SAMPLED_EXTENSION_NAME`
- `VK_EXT_MULTISAMPLED_RENDER_TO_SINGLE_SAMPLED_SPEC_VERSION`
- Extending [VkImageCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html):

  - [VK\_IMAGE\_CREATE\_MULTISAMPLED\_RENDER\_TO\_SINGLE\_SAMPLED\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_MULTISAMPLED\_RENDER\_TO\_SINGLE\_SAMPLED\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_MULTISAMPLED\_RENDER\_TO\_SINGLE\_SAMPLED\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SUBPASS\_RESOLVE\_PERFORMANCE\_QUERY\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
