[**VkIndirectCommandsPushConstantTokenEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsPushConstantTokenEXT.html) — Structure specifying layout token info for a single push constant command token

The `VkIndirectCommandsPushConstantTokenEXT` structure specifies the layout token info for [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_PUSH\_CONSTANT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html), [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_PUSH\_DATA\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html), [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_PUSH\_DATA\_SEQUENCE\_INDEX\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html), and [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_SEQUENCE\_INDEX\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) tokens.

```c
// Provided by VK_EXT_device_generated_commands
typedef struct VkIndirectCommandsPushConstantTokenEXT {
    VkPushConstantRange updateRange;
} VkIndirectCommandsPushConstantTokenEXT;
```

## Members

- `updateRange` is the push constant range that will be updated by the token.

## Description

The `stageFlags` member of `updateRange` is ignored.

### Valid Usage

- If the token type is [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_PUSH\_CONSTANT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) or [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_SEQUENCE\_INDEX\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html), `updateRange` **must** be contained within the push constant info used by [VkIndirectCommandsLayoutCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutCreateInfoEXT.html)
- If the token type is [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_PUSH\_DATA\_SEQUENCE\_INDEX\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) or [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_SEQUENCE\_INDEX\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html), the `size` member of `updateRange` **must** be 4
- If the token type is [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_PUSH\_DATA\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) or [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_PUSH\_DATA\_SEQUENCE\_INDEX\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html), the sum of the `offset` and `size` members of `updateRange` **must** be less than or equal to [`maxPushDataSize`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxPushDataSize)

## See Also

[VK\_EXT\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_generated_commands.html), [VkIndirectCommandsTokenDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenDataEXT.html), [VkPushConstantRange](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushConstantRange.html)
