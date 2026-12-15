[**VkCullModeFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCullModeFlagBits.html) — Bitmask controlling triangle culling

Once the orientation of triangles is determined, they are culled according to the [VkPipelineRasterizationStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationStateCreateInfo.html)::`cullMode` property of the currently active pipeline. Possible values are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkCullModeFlagBits {
    VK_CULL_MODE_NONE = 0,
    VK_CULL_MODE_FRONT_BIT = 0x00000001,
    VK_CULL_MODE_BACK_BIT = 0x00000002,
    VK_CULL_MODE_FRONT_AND_BACK = 0x00000003,
} VkCullModeFlagBits;
```

## Description

- [VK\_CULL\_MODE\_NONE](https://docs.vulkan.org/refpages/latest/refpages/source/VkCullModeFlagBits.html) specifies that no triangles are discarded.
- [VK\_CULL\_MODE\_FRONT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCullModeFlagBits.html) specifies that front-facing triangles are discarded.
- [VK\_CULL\_MODE\_BACK\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCullModeFlagBits.html) specifies that back-facing triangles are discarded.
- [VK\_CULL\_MODE\_FRONT\_AND\_BACK](https://docs.vulkan.org/refpages/latest/refpages/source/VkCullModeFlagBits.html) specifies that all triangles are discarded.

Following culling, fragments are produced for any triangles which have not been discarded.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkCullModeFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkCullModeFlags.html)
