[**VK_GGP_frame_token**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_GGP_frame_token.html) — device extension

## Description

This extension allows an application that uses the `VK_KHR_swapchain` extension in combination with a Google Games Platform surface provided by the `VK_GGP_stream_descriptor_surface` extension to associate a Google Games Platform frame token with a present operation.

## New Structures

- Extending [VkPresentInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentInfoKHR.html):

  - [VkPresentFrameTokenGGP](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentFrameTokenGGP.html)

## New Enum Constants

- `VK_GGP_FRAME_TOKEN_EXTENSION_NAME`
- `VK_GGP_FRAME_TOKEN_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PRESENT\_FRAME\_TOKEN\_GGP](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
