[**vkDebugReportMessageEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkDebugReportMessageEXT.html) — Inject a message into a debug stream

To inject its own messages into the debug stream, call:

```c
// Provided by VK_EXT_debug_report
void vkDebugReportMessageEXT(
    VkInstance instance,
    VkDebugReportFlagsEXT flags,
    VkDebugReportObjectTypeEXT objectType,
    uint64_t object,
    size_t location,
    int32_t messageCode,
    const char* pLayerPrefix,
    const char* pMessage);
```

## Parameters

- `instance` is the debug stream’s [VkInstance](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstance.html).
- `flags` specifies the [VkDebugReportFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportFlagBitsEXT.html) classification of this event/message.
- `objectType` is a [VkDebugReportObjectTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportObjectTypeEXT.html) specifying the type of object being used or created at the time the event was triggered.
- `object` is the object where the issue was detected. `object` **can** be [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html) if there is no object associated with the event.
- `location` is an application-defined value.
- `messageCode` is an application-defined value.
- `pLayerPrefix` is the abbreviation of the component making this event/message.
- `pMessage` is a null-terminated UTF-8 string detailing the trigger conditions.

## Description

The call will propagate through the layers and generate callback(s) as indicated by the message’s flags. The parameters are passed on to the callback in addition to the `pUserData` value that was defined at the time the callback was registered.

### Valid Usage

- `object` **must** be a Vulkan object or [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html)
- If `objectType` is not [VK\_DEBUG\_REPORT\_OBJECT\_TYPE\_UNKNOWN\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportObjectTypeEXT.html) and `object` is not [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), `object` **must** be a Vulkan object of the corresponding type associated with `objectType` as defined in [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#debug-report-object-types](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#debug-report-object-types)

## See Also

[VK\_EXT\_debug\_report](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_debug_report.html), [VkDebugReportFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportFlagsEXT.html), [VkDebugReportObjectTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportObjectTypeEXT.html), [VkInstance](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstance.html)
