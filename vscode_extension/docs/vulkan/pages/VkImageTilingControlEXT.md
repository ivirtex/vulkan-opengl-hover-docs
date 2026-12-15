[**VkImageTilingControlEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTilingControlEXT.html) — Specifies image tiling arrangement

Possible values of [VkImageTilingControlCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTilingControlCreateInfoEXT.html)::`tilingControl`, specifying image tiling arrangement, are:

```c
// Provided by VK_EXT_image_tiling_control
typedef enum VkImageTilingControlEXT {
    VK_IMAGE_TILING_CONTROL_DEFAULT_EXT = 0,
    VK_IMAGE_TILING_CONTROL_MIN_SIZE_EXT = 1,
    VK_IMAGE_TILING_CONTROL_MAX_PERFORMANCE_EXT = 2,
} VkImageTilingControlEXT;
```

## Description

- [VK\_IMAGE\_TILING\_CONTROL\_DEFAULT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTilingControlEXT.html) specifies that the image tiling arrangement balances memory size requirements and memory access performance. It is the same selection as with the [VkImageTilingControlCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTilingControlCreateInfoEXT.html) structure omitted from the `pNext` chain of [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html).
- [VK\_IMAGE\_TILING\_CONTROL\_MIN\_SIZE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTilingControlEXT.html) specifies that the image tiling arrangement minimizes memory size requirements with reduced consideration for memory access performance.
- [VK\_IMAGE\_TILING\_CONTROL\_MAX\_PERFORMANCE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTilingControlEXT.html) specifies that the image tiling arrangement maximizes memory access performance with reduced consideration for increases in memory size requirements.

These enumeration values only select the preferred tiling arrangement out of the subset that the implementation supports, which is dependent on the other image creation parameters.

There are cases where multiple enumeration values will result in the same tiling arrangement, especially for images with extents that are multiples of optimal tiling block sizes. For these cases, no tradeoff exists for the image.

The memory size requirements of the image are less than or equal when using [VK\_IMAGE\_TILING\_CONTROL\_MIN\_SIZE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTilingControlEXT.html). However, there are no performance guarantees when using [VK\_IMAGE\_TILING\_CONTROL\_MAX\_PERFORMANCE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTilingControlEXT.html) as image access times are dependent on other variables such as the shader access pattern.

## See Also

[VK\_EXT\_image\_tiling\_control](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_image_tiling_control.html), [VkImageTilingControlCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTilingControlCreateInfoEXT.html)
