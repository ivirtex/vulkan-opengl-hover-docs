[**vkUnregisterCustomBorderColorEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkUnregisterCustomBorderColorEXT.html) — Unregister a custom border color

To unregister a custom border color, call:

```c
// Provided by VK_EXT_custom_border_color with VK_EXT_descriptor_heap
void vkUnregisterCustomBorderColorEXT(
    VkDevice device,
    uint32_t index);
```

## Parameters

- `device` is the logical device where the border color is registered.
- `index` is the `uint32_t` index value to unregister.

### Valid Usage

- `index` **must** be less than [`maxCustomBorderColorSamplers`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxCustomBorderColorSamplers)

## See Also

[VK\_EXT\_custom\_border\_color](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_custom_border_color.html), [VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
