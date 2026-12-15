[**VK_KHR_maintenance2**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance2.html) — device extension

## Description

`VK_KHR_maintenance2` adds a collection of minor features that were intentionally left out or overlooked from the original Vulkan 1.0 release.

The new features are as follows:

- Allow the application to specify which aspect of an input attachment might be read for a given subpass.
- Allow implementations to express the clipping behavior of points.
- Allow creating images with usage flags that may not be supported for the base image’s format, but are supported for image views of the image that have a different but compatible format.
- Allow creating uncompressed image views of compressed images.
- Allow the application to select between an upper-left and lower-left origin for the tessellation domain space.
- Adds two new image layouts for depth stencil images to allow either the depth or stencil aspect to be read-only while the other aspect is writable.

## Input Attachment Specification

Input attachment specification allows an application to specify which aspect of a multi-aspect image (e.g. a depth/stencil format) will be accessed via a `subpassLoad` operation.

On some implementations there **may** be a performance penalty if the implementation does not know (at [vkCreateRenderPass](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateRenderPass.html) time) which aspect(s) of multi-aspect images **can** be accessed as input attachments.

## Promotion to Vulkan 1.1

All functionality in this extension is included in core Vulkan 1.1, with the KHR suffix omitted. The original type, enum, and command names are still available as aliases of the core functionality.

## New Structures

- [VkInputAttachmentAspectReferenceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkInputAttachmentAspectReferenceKHR.html)
- Extending [VkImageViewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateInfo.html):

  - [VkImageViewUsageCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewUsageCreateInfoKHR.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDevicePointClippingPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePointClippingPropertiesKHR.html)
- Extending [VkPipelineTessellationStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineTessellationStateCreateInfo.html):

  - [VkPipelineTessellationDomainOriginStateCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineTessellationDomainOriginStateCreateInfoKHR.html)
- Extending [VkRenderPassCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateInfo.html):

  - [VkRenderPassInputAttachmentAspectCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassInputAttachmentAspectCreateInfoKHR.html)

## New Enums

- [VkPointClippingBehaviorKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPointClippingBehaviorKHR.html)
- [VkTessellationDomainOriginKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkTessellationDomainOriginKHR.html)

## New Enum Constants

- `VK_KHR_MAINTENANCE2_EXTENSION_NAME`
- `VK_KHR_MAINTENANCE2_SPEC_VERSION`
- `VK_KHR_MAINTENANCE_2_EXTENSION_NAME`
- `VK_KHR_MAINTENANCE_2_SPEC_VERSION`
- Extending [VkImageCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html):

  - [VK\_IMAGE\_CREATE\_BLOCK\_TEXEL\_VIEW\_COMPATIBLE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html)
  - [VK\_IMAGE\_CREATE\_EXTENDED\_USAGE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html)
- Extending [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html):

  - [VK\_IMAGE\_LAYOUT\_DEPTH\_ATTACHMENT\_STENCIL\_READ\_ONLY\_OPTIMAL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
  - [VK\_IMAGE\_LAYOUT\_DEPTH\_READ\_ONLY\_STENCIL\_ATTACHMENT\_OPTIMAL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
- Extending [VkPointClippingBehavior](https://docs.vulkan.org/refpages/latest/refpages/source/VkPointClippingBehavior.html):

  - [VK\_POINT\_CLIPPING\_BEHAVIOR\_ALL\_CLIP\_PLANES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPointClippingBehaviorKHR.html)
  - [VK\_POINT\_CLIPPING\_BEHAVIOR\_USER\_CLIP\_PLANES\_ONLY\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPointClippingBehaviorKHR.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_IMAGE\_VIEW\_USAGE\_CREATE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_POINT\_CLIPPING\_PROPERTIES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PIPELINE\_TESSELLATION\_DOMAIN\_ORIGIN\_STATE\_CREATE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_RENDER\_PASS\_INPUT\_ATTACHMENT\_ASPECT\_CREATE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
- Extending [VkTessellationDomainOrigin](https://docs.vulkan.org/refpages/latest/refpages/source/VkTessellationDomainOrigin.html):

  - [VK\_TESSELLATION\_DOMAIN\_ORIGIN\_LOWER\_LEFT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkTessellationDomainOriginKHR.html)
  - [VK\_TESSELLATION\_DOMAIN\_ORIGIN\_UPPER\_LEFT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkTessellationDomainOriginKHR.html)

## Input Attachment Specification Example

Consider the case where a render pass has two subpasses and two attachments.

Attachment 0 has the format [VK\_FORMAT\_D24\_UNORM\_S8\_UINT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), attachment 1 has some color format.

Subpass 0 writes to attachment 0, subpass 1 reads only the depth information from attachment 0 (using inputAttachmentRead) and writes to attachment 1.

```c++
    VkInputAttachmentAspectReferenceKHR references[] = {
        {
            .subpass = 1,
            .inputAttachmentIndex = 0,
            .aspectMask = VK_IMAGE_ASPECT_DEPTH_BIT
        }
    };

    VkRenderPassInputAttachmentAspectCreateInfoKHR specifyAspects = {
        .sType = VK_STRUCTURE_TYPE_RENDER_PASS_INPUT_ATTACHMENT_ASPECT_CREATE_INFO_KHR,
        .pNext = NULL,
        .aspectReferenceCount = 1,
        .pAspectReferences = references
    };


    VkRenderPassCreateInfo createInfo = {
        ...
        .pNext = &specifyAspects,
        ...
    };

    vkCreateRenderPass(...);
```
