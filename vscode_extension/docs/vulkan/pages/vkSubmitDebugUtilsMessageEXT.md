[**vkSubmitDebugUtilsMessageEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkSubmitDebugUtilsMessageEXT.html) — Inject a message into a debug stream

To intentionally submit a debug message, call:

```c
// Provided by VK_EXT_debug_utils
void vkSubmitDebugUtilsMessageEXT(
    VkInstance instance,
    VkDebugUtilsMessageSeverityFlagBitsEXT messageSeverity,
    VkDebugUtilsMessageTypeFlagsEXT messageTypes,
    const VkDebugUtilsMessengerCallbackDataEXT* pCallbackData);
```

## Parameters

- `instance` is the debug stream’s [VkInstance](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstance.html).
- `messageSeverity` is a [VkDebugUtilsMessageSeverityFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessageSeverityFlagBitsEXT.html) value specifying the severity of this event/message.
- `messageTypes` is a bitmask of [VkDebugUtilsMessageTypeFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessageTypeFlagBitsEXT.html) specifying which type of event(s) to identify with this message.
- `pCallbackData` contains all the callback related data in the [VkDebugUtilsMessengerCallbackDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessengerCallbackDataEXT.html) structure.

## Description

The call will propagate through the layers and generate callback(s) as indicated by the message’s flags. The parameters are passed on to the callback in addition to the `pUserData` value that was defined at the time the messenger was registered.

### Valid Usage

- The `objectType` member of each element of `pCallbackData->pObjects` **must** not be [VK\_OBJECT\_TYPE\_UNKNOWN](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html)

## See Also

[VK\_EXT\_debug\_utils](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_debug_utils.html), [VkDebugUtilsMessageSeverityFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessageSeverityFlagBitsEXT.html), [VkDebugUtilsMessageTypeFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessageTypeFlagsEXT.html), [VkDebugUtilsMessengerCallbackDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessengerCallbackDataEXT.html), [VkInstance](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstance.html)
