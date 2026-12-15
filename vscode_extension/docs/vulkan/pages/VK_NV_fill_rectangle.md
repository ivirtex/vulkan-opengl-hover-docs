[**VK_NV_fill_rectangle**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_fill_rectangle.html) — device extension

## Description

This extension adds a new [VkPolygonMode](https://docs.vulkan.org/refpages/latest/refpages/source/VkPolygonMode.html) `enum` where a triangle is rasterized by computing and filling its axis-aligned screen-space bounding box, disregarding the actual triangle edges. This can be useful for drawing a rectangle without being split into two triangles with an internal edge. It is also useful to minimize the number of primitives that need to be drawn, particularly for a user interface.

## New Enum Constants

- `VK_NV_FILL_RECTANGLE_EXTENSION_NAME`
- `VK_NV_FILL_RECTANGLE_SPEC_VERSION`
- Extending [VkPolygonMode](https://docs.vulkan.org/refpages/latest/refpages/source/VkPolygonMode.html):

  - [VK\_POLYGON\_MODE\_FILL\_RECTANGLE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPolygonMode.html)
