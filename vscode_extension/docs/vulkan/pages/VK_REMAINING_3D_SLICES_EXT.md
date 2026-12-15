[**VK_REMAINING_3D_SLICES_EXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_REMAINING_3D_SLICES_EXT.html) — Sentinel for all remaining 3D slices

[VK\_REMAINING\_3D\_SLICES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VK_REMAINING_3D_SLICES_EXT.html) is a special constant value used for [VkImageViewSlicedCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewSlicedCreateInfoEXT.html)::`sliceCount` to indicate that all remaining 3D slices in an image after the first slice offset specified should be included in the view.

```c
#define VK_REMAINING_3D_SLICES_EXT (~0U)
```

## See Also

[VK\_EXT\_image\_sliced\_view\_of\_3d](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_image_sliced_view_of_3d.html)
