[**VkBlendOverlapEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOverlapEXT.html) — Enumerant specifying the blend overlap parameter

The weighting functions p0, p1, and p2 are defined in table [Advanced Blend Overlap Modes](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#framebuffer-blend-advanced-overlap-modes). In these functions, the A components of the source and destination colors are taken to indicate the portion of the pixel covered by the fragment (source) and the fragments previously accumulated in the pixel (destination). The functions p0, p1, and p2 approximate the relative portion of the pixel covered by the intersection of the source and destination, covered only by the source, and covered only by the destination, respectively.

Possible values of [VkPipelineColorBlendAdvancedStateCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineColorBlendAdvancedStateCreateInfoEXT.html)::`blendOverlap`, specifying the blend overlap functions, are:

```c
// Provided by VK_EXT_blend_operation_advanced
typedef enum VkBlendOverlapEXT {
    VK_BLEND_OVERLAP_UNCORRELATED_EXT = 0,
    VK_BLEND_OVERLAP_DISJOINT_EXT = 1,
    VK_BLEND_OVERLAP_CONJOINT_EXT = 2,
} VkBlendOverlapEXT;
```

## Description

- [VK\_BLEND\_OVERLAP\_UNCORRELATED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOverlapEXT.html) specifies that there is no correlation between the source and destination coverage.
- [VK\_BLEND\_OVERLAP\_CONJOINT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOverlapEXT.html) specifies that the source and destination coverage are considered to have maximal overlap.
- [VK\_BLEND\_OVERLAP\_DISJOINT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOverlapEXT.html) specifies that the source and destination coverage are considered to have minimal overlap.

| Overlap Mode | Weighting Equations |
|---|---|
| [VK\_BLEND\_OVERLAP\_UNCORRELATED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOverlapEXT.html) | `\begin{aligned} p_0(A_s,A_d) & = A_sA_d \\ p_1(A_s,A_d) & = A_s(1-A_d) \\ p_2(A_s,A_d) & = A_d(1-A_s) \\ \end{aligned}` |
| [VK\_BLEND\_OVERLAP\_CONJOINT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOverlapEXT.html) | `\begin{aligned} p_0(A_s,A_d) & = min(A_s,A_d) \\ p_1(A_s,A_d) & = max(A_s-A_d,0) \\ p_2(A_s,A_d) & = max(A_d-A_s,0) \\ \end{aligned}` |
| [VK\_BLEND\_OVERLAP\_DISJOINT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOverlapEXT.html) | `\begin{aligned} p_0(A_s,A_d) & = max(A_s+A_d-1,0) \\ p_1(A_s,A_d) & = min(A_s,1-A_d) \\ p_2(A_s,A_d) & = min(A_d,1-A_s) \\ \end{aligned}` |

Table 1. Advanced Blend Overlap Modes

## See Also

[VK\_EXT\_blend\_operation\_advanced](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_blend_operation_advanced.html), [VkColorBlendAdvancedEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorBlendAdvancedEXT.html), [VkPipelineColorBlendAdvancedStateCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineColorBlendAdvancedStateCreateInfoEXT.html)
