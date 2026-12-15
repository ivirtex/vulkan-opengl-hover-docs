[**VkPipelineFragmentDensityMapLayeredCreateInfoVALVE**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineFragmentDensityMapLayeredCreateInfoVALVE.html) — Structure specifying layered fragment density map info

The `VkPipelineFragmentDensityMapLayeredCreateInfoVALVE` structure is defined as:

```c
// Provided by VK_VALVE_fragment_density_map_layered
typedef struct VkPipelineFragmentDensityMapLayeredCreateInfoVALVE {
    VkStructureType sType;
    const void* pNext;
    uint32_t maxFragmentDensityMapLayers;
} VkPipelineFragmentDensityMapLayeredCreateInfoVALVE;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `maxFragmentDensityMapLayers` is the maximum number of layers which can be used with a fragment density map.

### Valid Usage

- `maxFragmentDensityMapLayers` **must** be less than or equal to [`maxFragmentDensityMapLayers`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxFragmentDensityMapLayers)

## See Also

[VK\_VALVE\_fragment\_density\_map\_layered](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VALVE_fragment_density_map_layered.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
