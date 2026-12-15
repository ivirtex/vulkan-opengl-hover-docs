[**VkProvokingVertexModeEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkProvokingVertexModeEXT.html) — Specify which vertex in a primitive is the provoking vertex

Possible values of [VkPipelineRasterizationProvokingVertexStateCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationProvokingVertexStateCreateInfoEXT.html)::`provokingVertexMode` are:

```c
// Provided by VK_EXT_provoking_vertex
typedef enum VkProvokingVertexModeEXT {
    VK_PROVOKING_VERTEX_MODE_FIRST_VERTEX_EXT = 0,
    VK_PROVOKING_VERTEX_MODE_LAST_VERTEX_EXT = 1,
} VkProvokingVertexModeEXT;
```

## Description

- [VK\_PROVOKING\_VERTEX\_MODE\_FIRST\_VERTEX\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkProvokingVertexModeEXT.html) specifies that the provoking vertex is the first non-adjacency vertex in the list of vertices used by a primitive.
- [VK\_PROVOKING\_VERTEX\_MODE\_LAST\_VERTEX\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkProvokingVertexModeEXT.html) specifies that the provoking vertex is the last non-adjacency vertex in the list of vertices used by a primitive.

These modes are described more precisely in [Primitive Topologies](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-primitive-topologies).

## See Also

[VK\_EXT\_provoking\_vertex](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_provoking_vertex.html), [VkPipelineRasterizationProvokingVertexStateCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationProvokingVertexStateCreateInfoEXT.html), [vkCmdSetProvokingVertexModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetProvokingVertexModeEXT.html)
