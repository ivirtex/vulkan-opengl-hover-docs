[**VkMultiDrawInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkMultiDrawInfoEXT.html) — Structure specifying a multi-draw command

The `VkMultiDrawInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_multi_draw
typedef struct VkMultiDrawInfoEXT {
    uint32_t firstVertex;
    uint32_t vertexCount;
} VkMultiDrawInfoEXT;
```

## Members

- `firstVertex` is the first vertex to draw.
- `vertexCount` is the number of vertices to draw.

## Description

The members of `VkMultiDrawInfoEXT` have the same meaning as the `firstVertex` and `vertexCount` parameters in [vkCmdDraw](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDraw.html).

## See Also

[VK\_EXT\_multi\_draw](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_multi_draw.html), [vkCmdDrawMultiEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawMultiEXT.html)
