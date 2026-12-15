[**VK_EXT_swapchain_colorspace**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_swapchain_colorspace.html) — instance extension

## Description

This extension expands [VkColorSpaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorSpaceKHR.html) to add support for most standard color spaces beyond [VK\_COLOR\_SPACE\_SRGB\_NONLINEAR\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorSpaceKHR.html). This extension also adds support for [VK\_COLOR\_SPACE\_PASS\_THROUGH\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorSpaceKHR.html) which allows applications to use color spaces not explicitly enumerated in [VkColorSpaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorSpaceKHR.html).

## New Enum Constants

- `VK_EXT_SWAPCHAIN_COLOR_SPACE_EXTENSION_NAME`
- `VK_EXT_SWAPCHAIN_COLOR_SPACE_SPEC_VERSION`
- Extending [VkColorSpaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorSpaceKHR.html):

  - [VK\_COLOR\_SPACE\_ADOBERGB\_LINEAR\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorSpaceKHR.html)
  - [VK\_COLOR\_SPACE\_ADOBERGB\_NONLINEAR\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorSpaceKHR.html)
  - [VK\_COLOR\_SPACE\_BT2020\_LINEAR\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorSpaceKHR.html)
  - [VK\_COLOR\_SPACE\_BT709\_LINEAR\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorSpaceKHR.html)
  - [VK\_COLOR\_SPACE\_BT709\_NONLINEAR\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorSpaceKHR.html)
  - [VK\_COLOR\_SPACE\_DCI\_P3\_LINEAR\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorSpaceKHR.html)
  - [VK\_COLOR\_SPACE\_DCI\_P3\_NONLINEAR\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorSpaceKHR.html)
  - [VK\_COLOR\_SPACE\_DISPLAY\_P3\_LINEAR\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorSpaceKHR.html)
  - [VK\_COLOR\_SPACE\_DISPLAY\_P3\_NONLINEAR\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorSpaceKHR.html)
  - [VK\_COLOR\_SPACE\_DOLBYVISION\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorSpaceKHR.html)
  - [VK\_COLOR\_SPACE\_EXTENDED\_SRGB\_LINEAR\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorSpaceKHR.html)
  - [VK\_COLOR\_SPACE\_EXTENDED\_SRGB\_NONLINEAR\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorSpaceKHR.html)
  - [VK\_COLOR\_SPACE\_HDR10\_HLG\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorSpaceKHR.html)
  - [VK\_COLOR\_SPACE\_HDR10\_ST2084\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorSpaceKHR.html)
  - [VK\_COLOR\_SPACE\_PASS\_THROUGH\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorSpaceKHR.html)
