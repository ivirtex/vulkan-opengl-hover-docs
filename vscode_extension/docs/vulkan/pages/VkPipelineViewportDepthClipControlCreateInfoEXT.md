[**VkPipelineViewportDepthClipControlCreateInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineViewportDepthClipControlCreateInfoEXT.html) — Structure specifying parameters of a newly created pipeline depth clip control state

The `VkPipelineViewportDepthClipControlCreateInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_depth_clip_control
typedef struct VkPipelineViewportDepthClipControlCreateInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkBool32 negativeOneToOne;
} VkPipelineViewportDepthClipControlCreateInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `negativeOneToOne` sets the zm in the *view volume* to -wc.

### Valid Usage

- If the [`depthClipControl`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-depthClipControl) feature is not enabled, `negativeOneToOne` **must** be [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html)

## See Also

[VK\_EXT\_depth\_clip\_control](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_depth_clip_control.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
