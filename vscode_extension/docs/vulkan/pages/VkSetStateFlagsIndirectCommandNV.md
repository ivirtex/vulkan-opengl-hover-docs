[**VkSetStateFlagsIndirectCommandNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSetStateFlagsIndirectCommandNV.html) — Structure specifying input data for a single state flag command token

The `VkSetStateFlagsIndirectCommandNV` structure specifies the input data for the [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_STATE\_FLAGS\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeNV.html) token. Which state is changed depends on the [VkIndirectStateFlagBitsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectStateFlagBitsNV.html) specified at `VkIndirectCommandsLayoutNV` creation time.

```c
// Provided by VK_NV_device_generated_commands
typedef struct VkSetStateFlagsIndirectCommandNV {
    uint32_t data;
} VkSetStateFlagsIndirectCommandNV;
```

## Members

- `data` encodes packed state that this command alters.

  - Bit `0`: If set represents [VK\_FRONT\_FACE\_CLOCKWISE](https://docs.vulkan.org/refpages/latest/refpages/source/VkFrontFace.html), otherwise [VK\_FRONT\_FACE\_COUNTER\_CLOCKWISE](https://docs.vulkan.org/refpages/latest/refpages/source/VkFrontFace.html)

## See Also

[VK\_NV\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_device_generated_commands.html)
