[**VkDepthClampModeEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDepthClampModeEXT.html) — Modes that determine the depth clamp range

Possible values of [VkPipelineViewportDepthClampControlCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineViewportDepthClampControlCreateInfoEXT.html)::`depthClampMode`, specifying which range should be used for depth clamping, are:

```c
// Provided by VK_EXT_depth_clamp_control
typedef enum VkDepthClampModeEXT {
    VK_DEPTH_CLAMP_MODE_VIEWPORT_RANGE_EXT = 0,
    VK_DEPTH_CLAMP_MODE_USER_DEFINED_RANGE_EXT = 1,
} VkDepthClampModeEXT;
```

## Description

- [VK\_DEPTH\_CLAMP\_MODE\_VIEWPORT\_RANGE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDepthClampModeEXT.html) specifies that the depth clamp range follows the viewport depth range. The depth clamp range of each viewport will implicitly be set to zmin = min(n,f) and zmax = max(n,f), where n and f are the `minDepth` and `maxDepth` depth range values of the viewport.
- [VK\_DEPTH\_CLAMP\_MODE\_USER\_DEFINED\_RANGE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDepthClampModeEXT.html) specifies that a single user-defined depth clamp range will be used for all viewports. The user-defined depth clamp range is defined by the `minDepthClamp` and `maxDepthClamp` members of [VkDepthClampRangeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDepthClampRangeEXT.html).

## See Also

[VK\_EXT\_depth\_clamp\_control](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_depth_clamp_control.html), [VkPipelineViewportDepthClampControlCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineViewportDepthClampControlCreateInfoEXT.html), [vkCmdSetDepthClampRangeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDepthClampRangeEXT.html)
