[**VkImageViewMinLodCreateInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewMinLodCreateInfoEXT.html) — Structure describing the minimum LOD of an image view

The `VkImageViewMinLodCreateInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_image_view_min_lod
typedef struct VkImageViewMinLodCreateInfoEXT {
    VkStructureType sType;
    const void* pNext;
    float minLod;
} VkImageViewMinLodCreateInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `minLod` is the value to clamp the minimum LOD accessible by this [VkImageView](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageView.html).

## Description

If the `pNext` chain includes a `VkImageViewMinLodCreateInfoEXT` structure, then that structure includes a parameter specifying a value to clamp the minimum LOD value during [Image Level(s) Selection](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-image-level-selection), [Texel Gathering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-gather) and [Integer Texel Coordinate Operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-integer-coordinate-operations).

If the image view contains `VkImageViewMinLodCreateInfoEXT` and it is used as part of a sampling operation:

minLodFloatimageView = `minLod`

otherwise:

minLodFloatimageView = 0.0

An integer variant of this parameter is also defined for sampling operations which access integer mipmap levels:

minLodIntegerimageView = ⌊minLodFloatimageView⌋

### Valid Usage

- If the [`minLod`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-minLod) feature is not enabled, `minLod` **must** be `0.0`
- `minLod` **must** be less than or equal to the index of the last mipmap level accessible to the view

## See Also

[VK\_EXT\_image\_view\_min\_lod](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_image_view_min_lod.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
