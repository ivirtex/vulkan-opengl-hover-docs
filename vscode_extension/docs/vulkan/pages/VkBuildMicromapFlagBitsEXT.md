[**VkBuildMicromapFlagBitsEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildMicromapFlagBitsEXT.html) — Bitmask specifying additional parameters for micromap builds

Bits which **can** be set in [VkMicromapBuildInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapBuildInfoEXT.html)::`flags` specifying additional parameters for micromap builds, are:

```c
// Provided by VK_EXT_opacity_micromap
typedef enum VkBuildMicromapFlagBitsEXT {
    VK_BUILD_MICROMAP_PREFER_FAST_TRACE_BIT_EXT = 0x00000001,
    VK_BUILD_MICROMAP_PREFER_FAST_BUILD_BIT_EXT = 0x00000002,
    VK_BUILD_MICROMAP_ALLOW_COMPACTION_BIT_EXT = 0x00000004,
} VkBuildMicromapFlagBitsEXT;
```

## Description

- [VK\_BUILD\_MICROMAP\_PREFER\_FAST\_TRACE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildMicromapFlagBitsEXT.html) specifies that the given micromap build **should** prioritize trace performance over build time.
- [VK\_BUILD\_MICROMAP\_PREFER\_FAST\_BUILD\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildMicromapFlagBitsEXT.html) specifies that the given micromap build **should** prioritize build time over trace performance.
- [VK\_BUILD\_MICROMAP\_ALLOW\_COMPACTION\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildMicromapFlagBitsEXT.html) specifies that the micromap **can** act as the source for a [copy micromap command](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#micromap-copying) with `mode` of [VK\_COPY\_MICROMAP\_MODE\_COMPACT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMicromapModeEXT.html) to produce a compacted micromap.

## See Also

[VK\_EXT\_opacity\_micromap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_opacity_micromap.html), [VkBuildMicromapFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildMicromapFlagsEXT.html)
