[**VkImageTilingControlCreateInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTilingControlCreateInfoEXT.html) — Specifies additional creation parameters for image tiling

If the `pNext` chain of [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html) includes a `VkImageTilingControlCreateInfoEXT` structure, then that structure specifies the optimal tiling arrangement for this image.

The `VkImageTilingControlCreateInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_image_tiling_control
typedef struct VkImageTilingControlCreateInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkImageTilingControlEXT tilingControl;
} VkImageTilingControlCreateInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `tilingControl` is a [VkImageTilingControlEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTilingControlEXT.html) value specifying the optimal tiling arrangement for the image.

### Valid Usage

- If `VkImageTilingControlCreateInfoEXT`::`tilingControl` is not [VK\_IMAGE\_TILING\_CONTROL\_DEFAULT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTilingControlEXT.html), the [`imageTilingControl`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-imageTilingControl) feature **must** be enabled
- If `VkImageTilingControlCreateInfoEXT`::`tilingControl` is not [VK\_IMAGE\_TILING\_CONTROL\_DEFAULT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTilingControlEXT.html), [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html)::`tiling` **must** not be [VK\_IMAGE\_TILING\_LINEAR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html)

## See Also

[VK\_EXT\_image\_tiling\_control](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_image_tiling_control.html), [VkImageTilingControlEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTilingControlEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
