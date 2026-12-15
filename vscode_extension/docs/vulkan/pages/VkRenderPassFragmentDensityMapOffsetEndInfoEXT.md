[**VkRenderPassFragmentDensityMapOffsetEndInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassFragmentDensityMapOffsetEndInfoEXT.html) — Structure specifying fragment density map offset subpass end information

If the [VkSubpassEndInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassEndInfo.html)::`pNext` chain or [VkRenderingEndInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingEndInfoEXT.html)::`pNext` chain includes a `VkRenderPassFragmentDensityMapOffsetEndInfoEXT` structure, then that structure includes an array of fragment density map offsets per layer for the render pass.

The `VkRenderPassFragmentDensityMapOffsetEndInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_fragment_density_map_offset
typedef struct VkRenderPassFragmentDensityMapOffsetEndInfoEXT {
    VkStructureType sType;
    const void* pNext;
    uint32_t fragmentDensityOffsetCount;
    const VkOffset2D* pFragmentDensityOffsets;
} VkRenderPassFragmentDensityMapOffsetEndInfoEXT;
```

```c
// Provided by VK_QCOM_fragment_density_map_offset
// Equivalent to VkRenderPassFragmentDensityMapOffsetEndInfoEXT
typedef VkRenderPassFragmentDensityMapOffsetEndInfoEXT VkSubpassFragmentDensityMapOffsetEndInfoQCOM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `fragmentDensityOffsetCount` is the number of offsets being specified.
- `pFragmentDensityOffsets` is a pointer to an array of [VkOffset2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkOffset2D.html) structs, each of which describes the offset per layer.

## Description

The array elements are given per `layer` as defined by [Fetch Density Value](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragmentdensitymap-fetch-density-value), where index = layer. Each (x,y) offset is in framebuffer pixels and shifts the fetch of the fragment density map by that amount. Offsets can be positive or negative.

If neither the [VkSubpassEndInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassEndInfo.html)::`pNext` chain for the last subpass of a render pass nor the [VkRenderingEndInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingEndInfoEXT.html)::`pNext` chain of a dynamic render pass include `VkRenderPassFragmentDensityMapOffsetEndInfoEXT`, or if `fragmentDensityOffsetCount` is zero, then the offset (0,0) is used for [Fetch Density Value](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragmentdensitymap-fetch-density-value).

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassFragmentDensityMapOffsetEndInfoEXT.html#_description)

## See Also

[VK\_EXT\_fragment\_density\_map\_offset](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_fragment_density_map_offset.html), [VK\_QCOM\_fragment\_density\_map\_offset](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_fragment_density_map_offset.html), [VkOffset2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkOffset2D.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
