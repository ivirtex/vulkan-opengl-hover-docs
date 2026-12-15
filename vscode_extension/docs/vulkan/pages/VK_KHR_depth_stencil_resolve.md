[**VK_KHR_depth_stencil_resolve**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_depth_stencil_resolve.html) — device extension

## Description

This extension adds support for automatically resolving multisampled depth/stencil attachments in a subpass in a similar manner as for color attachments.

Multisampled color attachments can be resolved at the end of a subpass by specifying `pResolveAttachments` entries corresponding to the `pColorAttachments` array entries. This does not allow for a way to map the resolve attachments to the depth/stencil attachment. The [vkCmdResolveImage](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdResolveImage.html) command does not allow for depth/stencil images. While there are other ways to resolve the depth/stencil attachment, they can give sub-optimal performance. Extending the `VkSubpassDescription2` in this extension allows an application to add a `pDepthStencilResolveAttachment`, that is similar to the color `pResolveAttachments`, that the `pDepthStencilAttachment` can be resolved into.

Depth and stencil samples are resolved to a single value based on the resolve mode. The set of possible resolve modes is defined in the [VkResolveModeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBits.html) enum. The [VK\_RESOLVE\_MODE\_SAMPLE\_ZERO\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBitsKHR.html) mode is the only mode that is required of all implementations (that support the extension or support Vulkan 1.2 or higher). Some implementations may also support averaging (the same as color sample resolve) or taking the minimum or maximum sample, which may be more suitable for depth/stencil resolve.

## Promotion to Vulkan 1.2

All functionality in this extension is included in core Vulkan 1.2, with the KHR suffix omitted. The original type, enum, and command names are still available as aliases of the core functionality.

## New Structures

- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceDepthStencilResolvePropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDepthStencilResolvePropertiesKHR.html)
- Extending [VkSubpassDescription2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescription2.html):

  - [VkSubpassDescriptionDepthStencilResolveKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescriptionDepthStencilResolveKHR.html)

## New Enums

- [VkResolveModeFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBitsKHR.html)

## New Bitmasks

- [VkResolveModeFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagsKHR.html)

## New Enum Constants

- `VK_KHR_DEPTH_STENCIL_RESOLVE_EXTENSION_NAME`
- `VK_KHR_DEPTH_STENCIL_RESOLVE_SPEC_VERSION`
- Extending [VkResolveModeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBits.html):

  - [VK\_RESOLVE\_MODE\_AVERAGE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBitsKHR.html)
  - [VK\_RESOLVE\_MODE\_MAX\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBitsKHR.html)
  - [VK\_RESOLVE\_MODE\_MIN\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBitsKHR.html)
  - [VK\_RESOLVE\_MODE\_NONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBitsKHR.html)
  - [VK\_RESOLVE\_MODE\_SAMPLE\_ZERO\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBitsKHR.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_DEPTH\_STENCIL\_RESOLVE\_PROPERTIES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SUBPASS\_DESCRIPTION\_DEPTH\_STENCIL\_RESOLVE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## Additional Resources

- GDC 2019

  - [`video`](https://www.youtube.com/watch?v=GnnEmJFFC7Q&feature=youtu.be&t=1983)
  - [`slides`](https://www.khronos.org/assets/uploads/developers/library/2019-gdc/Vulkan-Depth-Stencil-Resolve-GDC-Mar19.pdf)
