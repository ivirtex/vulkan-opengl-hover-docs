[**VK_NVX_image_view_handle**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NVX_image_view_handle.html) — device extension

## Description

This extension allows applications to query an opaque handle from an image view for use as a sampled image or storage image. This provides no direct functionality itself.

## New Commands

- [vkGetDeviceCombinedImageSamplerIndexNVX](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceCombinedImageSamplerIndexNVX.html)
- [vkGetImageViewAddressNVX](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageViewAddressNVX.html)
- [vkGetImageViewHandle64NVX](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageViewHandle64NVX.html)
- [vkGetImageViewHandleNVX](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageViewHandleNVX.html)

## New Structures

- [VkImageViewAddressPropertiesNVX](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewAddressPropertiesNVX.html)
- [VkImageViewHandleInfoNVX](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewHandleInfoNVX.html)

## New Enum Constants

- `VK_NVX_IMAGE_VIEW_HANDLE_EXTENSION_NAME`
- `VK_NVX_IMAGE_VIEW_HANDLE_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_IMAGE\_VIEW\_ADDRESS\_PROPERTIES\_NVX](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMAGE\_VIEW\_HANDLE\_INFO\_NVX](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
