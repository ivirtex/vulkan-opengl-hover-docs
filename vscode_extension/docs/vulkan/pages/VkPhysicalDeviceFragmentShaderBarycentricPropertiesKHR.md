[**VkPhysicalDeviceFragmentShaderBarycentricPropertiesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFragmentShaderBarycentricPropertiesKHR.html) — Structure describing fragment shader barycentric limits of an implementation

The `VkPhysicalDeviceFragmentShaderBarycentricPropertiesKHR` structure is defined as:

```c
// Provided by VK_KHR_fragment_shader_barycentric with VK_EXT_provoking_vertex
typedef struct VkPhysicalDeviceFragmentShaderBarycentricPropertiesKHR {
    VkStructureType sType;
    void* pNext;
    VkBool32 triStripVertexOrderIndependentOfProvokingVertex;
} VkPhysicalDeviceFragmentShaderBarycentricPropertiesKHR;
```

## Members

- When the [provoking vertex mode](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#vertexpostproc-flatshading) is [VK\_PROVOKING\_VERTEX\_MODE\_LAST\_VERTEX\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkProvokingVertexModeEXT.html), and the primitive order is odd in a triangle strip, the ordering of vertices is defined in [last vertex table](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-barycentric-order-table-last-vertex). `triStripVertexOrderIndependentOfProvokingVertex` equal to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) indicates that the implementation ignores this and uses the vertex order defined by [VK\_PROVOKING\_VERTEX\_MODE\_FIRST\_VERTEX\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkProvokingVertexModeEXT.html) instead.

## Description

If the `VkPhysicalDeviceFragmentShaderBarycentricPropertiesKHR` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

## See Also

[VK\_EXT\_provoking\_vertex](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_provoking_vertex.html), [VK\_KHR\_fragment\_shader\_barycentric](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_fragment_shader_barycentric.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
