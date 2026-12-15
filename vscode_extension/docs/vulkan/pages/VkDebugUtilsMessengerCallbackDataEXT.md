[**VkDebugUtilsMessengerCallbackDataEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessengerCallbackDataEXT.html) — Structure specifying parameters returned to the callback

The definition of `VkDebugUtilsMessengerCallbackDataEXT` is:

```c
// Provided by VK_EXT_debug_utils
typedef struct VkDebugUtilsMessengerCallbackDataEXT {
    VkStructureType sType;
    const void* pNext;
    VkDebugUtilsMessengerCallbackDataFlagsEXT flags;
    const char* pMessageIdName;
    int32_t messageIdNumber;
    const char* pMessage;
    uint32_t queueLabelCount;
    const VkDebugUtilsLabelEXT* pQueueLabels;
    uint32_t cmdBufLabelCount;
    const VkDebugUtilsLabelEXT* pCmdBufLabels;
    uint32_t objectCount;
    const VkDebugUtilsObjectNameInfoEXT* pObjects;
} VkDebugUtilsMessengerCallbackDataEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is `0` and is reserved for future use.
- `pMessageIdName` is `NULL` or a null-terminated UTF-8 string that identifies the particular message ID that is associated with the provided message. If the message corresponds to a validation layer message, then this string will be the VUID.
- `messageIdNumber` is the ID number of the triggering message. If the message corresponds to a validation layer message, then this number is an internal hash of the VUID.
- `pMessage` is `NULL` if `messageTypes` is equal to [VK\_DEBUG\_UTILS\_MESSAGE\_TYPE\_DEVICE\_ADDRESS\_BINDING\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessageTypeFlagBitsEXT.html), or a null-terminated UTF-8 string detailing the trigger conditions. If the message corresponds to a validation layer message, then this will contain the main message with the Specification text and link.
- `queueLabelCount` is a count of items contained in the `pQueueLabels` array.
- `pQueueLabels` is `NULL` or a pointer to an array of [VkDebugUtilsLabelEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsLabelEXT.html) active in the current `VkQueue` at the time the callback was triggered. Refer to [Queue Labels](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#debugging-queue-labels) for more information.
- `cmdBufLabelCount` is a count of items contained in the `pCmdBufLabels` array.
- `pCmdBufLabels` is `NULL` or a pointer to an array of [VkDebugUtilsLabelEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsLabelEXT.html) active in the current `VkCommandBuffer` at the time the callback was triggered. Refer to [Command Buffer Labels](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#debugging-command-buffer-labels) for more information.
- `objectCount` is a count of items contained in the `pObjects` array.
- `pObjects` is a pointer to an array of [VkDebugUtilsObjectNameInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsObjectNameInfoEXT.html) objects related to the detected issue. The array is roughly in order of importance, but the 0th element is always guaranteed to be the most important object for this message.

## Description

> This structure should only be considered valid during the lifetime of the triggered callback.

Since adding queue and command buffer labels behaves like pushing and popping onto a stack, the order of both `pQueueLabels` and `pCmdBufLabels` is based on the order the labels were defined. The result is that the first label in either `pQueueLabels` or `pCmdBufLabels` will be the first defined (and therefore the oldest) while the last label in each list will be the most recent.

> `pQueueLabels` will only be non-`NULL` if one of the objects in `pObjects` can be related directly to a defined `VkQueue` which has had one or more labels associated with it.
>
> Likewise, `pCmdBufLabels` will only be non-`NULL` if one of the objects in `pObjects` can be related directly to a defined `VkCommandBuffer` which has had one or more labels associated with it. Additionally, while command buffer labels allow for beginning and ending across different command buffers, the debug messaging framework **cannot** guarantee that labels in `pCmdBufLabels` will contain those defined outside of the associated command buffer. This is partially due to the fact that the association of one command buffer with another may not have been defined at the time the debug message is triggered.

## See Also

[PFN\_vkDebugUtilsMessengerCallbackEXT](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkDebugUtilsMessengerCallbackEXT.html), [VK\_EXT\_debug\_utils](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_debug_utils.html), [VkDebugUtilsLabelEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsLabelEXT.html), [VkDebugUtilsMessengerCallbackDataFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessengerCallbackDataFlagsEXT.html), [VkDebugUtilsObjectNameInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsObjectNameInfoEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkSubmitDebugUtilsMessageEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkSubmitDebugUtilsMessageEXT.html)
