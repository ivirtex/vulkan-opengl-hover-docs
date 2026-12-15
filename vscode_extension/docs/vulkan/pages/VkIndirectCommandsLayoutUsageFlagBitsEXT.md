[**VkIndirectCommandsLayoutUsageFlagBitsEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutUsageFlagBitsEXT.html) — Bitmask specifying allowed usage of an indirect commands layout

Bits which **can** be set in [VkIndirectCommandsLayoutCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutCreateInfoEXT.html)::`flags`, specifying usage hints of an indirect command layout, are:

```c
// Provided by VK_EXT_device_generated_commands
typedef enum VkIndirectCommandsLayoutUsageFlagBitsEXT {
    VK_INDIRECT_COMMANDS_LAYOUT_USAGE_EXPLICIT_PREPROCESS_BIT_EXT = 0x00000001,
    VK_INDIRECT_COMMANDS_LAYOUT_USAGE_UNORDERED_SEQUENCES_BIT_EXT = 0x00000002,
} VkIndirectCommandsLayoutUsageFlagBitsEXT;
```

## Description

- [VK\_INDIRECT\_COMMANDS\_LAYOUT\_USAGE\_EXPLICIT\_PREPROCESS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutUsageFlagBitsEXT.html) specifies that the layout is always used with the manual preprocessing step through calling [vkCmdPreprocessGeneratedCommandsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPreprocessGeneratedCommandsEXT.html) and executed by [vkCmdExecuteGeneratedCommandsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdExecuteGeneratedCommandsEXT.html) with `isPreprocessed` set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html).
- [VK\_INDIRECT\_COMMANDS\_LAYOUT\_USAGE\_UNORDERED\_SEQUENCES\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutUsageFlagBitsEXT.html) specifies that the processing of sequences will happen at an implementation-dependent order, which is not guaranteed to be deterministic using the same input data. This flag is ignored when the `shaderStages` is [VK\_SHADER\_STAGE\_COMPUTE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) as it is implied that the dispatch sequence is always unordered.

## See Also

[VK\_EXT\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_generated_commands.html), [VkIndirectCommandsLayoutUsageFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutUsageFlagsEXT.html)
