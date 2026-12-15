[**VkIndirectCommandsLayoutUsageFlagBitsNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutUsageFlagBitsNV.html) — Bitmask specifying allowed usage of an indirect commands layout

Bits which **can** be set in [VkIndirectCommandsLayoutCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutCreateInfoNV.html)::`flags`, specifying usage hints of an indirect command layout, are:

```c
// Provided by VK_NV_device_generated_commands
typedef enum VkIndirectCommandsLayoutUsageFlagBitsNV {
    VK_INDIRECT_COMMANDS_LAYOUT_USAGE_EXPLICIT_PREPROCESS_BIT_NV = 0x00000001,
    VK_INDIRECT_COMMANDS_LAYOUT_USAGE_INDEXED_SEQUENCES_BIT_NV = 0x00000002,
    VK_INDIRECT_COMMANDS_LAYOUT_USAGE_UNORDERED_SEQUENCES_BIT_NV = 0x00000004,
} VkIndirectCommandsLayoutUsageFlagBitsNV;
```

## Description

- [VK\_INDIRECT\_COMMANDS\_LAYOUT\_USAGE\_EXPLICIT\_PREPROCESS\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutUsageFlagBitsNV.html) specifies that the layout is always used with the manual preprocessing step through calling [vkCmdPreprocessGeneratedCommandsNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPreprocessGeneratedCommandsNV.html) and executed by [vkCmdExecuteGeneratedCommandsNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdExecuteGeneratedCommandsNV.html) with `isPreprocessed` set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html).
- [VK\_INDIRECT\_COMMANDS\_LAYOUT\_USAGE\_INDEXED\_SEQUENCES\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutUsageFlagBitsNV.html) specifies that the input data for the sequences is not implicitly indexed from 0..sequencesUsed, but an application-provided `VkBuffer` encoding the index is provided.
- [VK\_INDIRECT\_COMMANDS\_LAYOUT\_USAGE\_UNORDERED\_SEQUENCES\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutUsageFlagBitsNV.html) specifies that the processing of sequences **can** happen at an implementation-dependent order, which is not guaranteed to be coherent using the same input data. This flag is ignored when the `pipelineBindPoint` is [VK\_PIPELINE\_BIND\_POINT\_COMPUTE](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html) as it is implied that the dispatch sequence is always unordered.

## See Also

[VK\_NV\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_device_generated_commands.html), [VkIndirectCommandsLayoutUsageFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutUsageFlagsNV.html)
