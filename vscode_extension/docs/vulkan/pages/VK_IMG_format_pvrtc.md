[**VK_IMG_format_pvrtc**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_IMG_format_pvrtc.html) — device extension

## Description

`VK_IMG_format_pvrtc` provides additional texture compression functionality specific to Imagination Technologies PowerVR Texture compression format (called PVRTC).

> As also noted in the [Khronos Data Format Specification](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#data-format), PVRTC1 images must have dimensions that are a power of two.

## Deprecation

Both PVRTC1 and PVRTC2 are slower than standard image formats on PowerVR GPUs, and support will be removed from future hardware.

## New Enum Constants

- `VK_IMG_FORMAT_PVRTC_EXTENSION_NAME`
- `VK_IMG_FORMAT_PVRTC_SPEC_VERSION`
- Extending [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html):

  - [VK\_FORMAT\_PVRTC1\_2BPP\_SRGB\_BLOCK\_IMG](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_PVRTC1\_2BPP\_UNORM\_BLOCK\_IMG](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_PVRTC1\_4BPP\_SRGB\_BLOCK\_IMG](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_PVRTC1\_4BPP\_UNORM\_BLOCK\_IMG](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_PVRTC2\_2BPP\_SRGB\_BLOCK\_IMG](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_PVRTC2\_2BPP\_UNORM\_BLOCK\_IMG](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_PVRTC2\_4BPP\_SRGB\_BLOCK\_IMG](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_PVRTC2\_4BPP\_UNORM\_BLOCK\_IMG](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
