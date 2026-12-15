[**VkCopyMicromapModeEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMicromapModeEXT.html) — Micromap copy mode

Possible values of `mode` specifying additional operations to perform during the copy, are:

```c
// Provided by VK_EXT_opacity_micromap
typedef enum VkCopyMicromapModeEXT {
    VK_COPY_MICROMAP_MODE_CLONE_EXT = 0,
    VK_COPY_MICROMAP_MODE_SERIALIZE_EXT = 1,
    VK_COPY_MICROMAP_MODE_DESERIALIZE_EXT = 2,
    VK_COPY_MICROMAP_MODE_COMPACT_EXT = 3,
} VkCopyMicromapModeEXT;
```

## Description

- [VK\_COPY\_MICROMAP\_MODE\_CLONE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMicromapModeEXT.html) creates a direct copy of the micromap specified in `src` into the one specified by `dst`. The `dst` micromap **must** have been created with the same parameters as `src`.
- [VK\_COPY\_MICROMAP\_MODE\_SERIALIZE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMicromapModeEXT.html) serializes the micromap to a semi-opaque format which can be reloaded on a compatible implementation.
- [VK\_COPY\_MICROMAP\_MODE\_DESERIALIZE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMicromapModeEXT.html) deserializes the semi-opaque serialization format in the buffer to the micromap.
- [VK\_COPY\_MICROMAP\_MODE\_COMPACT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMicromapModeEXT.html) creates a more compact version of a micromap `src` into `dst`. The micromap `dst` **must** have been created with a size at least as large as that returned by [vkCmdWriteMicromapsPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteMicromapsPropertiesEXT.html) after the build of the micromap specified by `src`.

## See Also

[VK\_EXT\_opacity\_micromap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_opacity_micromap.html), [VkCopyMemoryToMicromapInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryToMicromapInfoEXT.html), [VkCopyMicromapInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMicromapInfoEXT.html), [VkCopyMicromapToMemoryInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMicromapToMemoryInfoEXT.html)
