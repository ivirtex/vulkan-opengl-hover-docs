[**VkGraphicsPipelineLibraryFlagBitsEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineLibraryFlagBitsEXT.html) — Bitmask specifying the subset of a graphics pipeline to compile

Possible values of the `flags` member of [VkGraphicsPipelineLibraryCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineLibraryCreateInfoEXT.html), specifying the subsets of a graphics pipeline to compile are:

```c
// Provided by VK_EXT_graphics_pipeline_library
typedef enum VkGraphicsPipelineLibraryFlagBitsEXT {
    VK_GRAPHICS_PIPELINE_LIBRARY_VERTEX_INPUT_INTERFACE_BIT_EXT = 0x00000001,
    VK_GRAPHICS_PIPELINE_LIBRARY_PRE_RASTERIZATION_SHADERS_BIT_EXT = 0x00000002,
    VK_GRAPHICS_PIPELINE_LIBRARY_FRAGMENT_SHADER_BIT_EXT = 0x00000004,
    VK_GRAPHICS_PIPELINE_LIBRARY_FRAGMENT_OUTPUT_INTERFACE_BIT_EXT = 0x00000008,
} VkGraphicsPipelineLibraryFlagBitsEXT;
```

## Description

- [VK\_GRAPHICS\_PIPELINE\_LIBRARY\_VERTEX\_INPUT\_INTERFACE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineLibraryFlagBitsEXT.html) specifies that a pipeline will include [vertex input interface state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets-vertex-input).
- [VK\_GRAPHICS\_PIPELINE\_LIBRARY\_PRE\_RASTERIZATION\_SHADERS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineLibraryFlagBitsEXT.html) specifies that a pipeline will include [pre-rasterization shader state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets-pre-rasterization).
- [VK\_GRAPHICS\_PIPELINE\_LIBRARY\_FRAGMENT\_SHADER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineLibraryFlagBitsEXT.html) specifies that a pipeline will include [fragment shader state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets-fragment-shader).
- [VK\_GRAPHICS\_PIPELINE\_LIBRARY\_FRAGMENT\_OUTPUT\_INTERFACE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineLibraryFlagBitsEXT.html) specifies that a pipeline will include [fragment output interface state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets-fragment-output).

## See Also

[VK\_EXT\_graphics\_pipeline\_library](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_graphics_pipeline_library.html), [VkGraphicsPipelineLibraryFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineLibraryFlagsEXT.html)
