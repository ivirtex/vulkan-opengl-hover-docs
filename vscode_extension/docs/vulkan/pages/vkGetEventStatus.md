[**vkGetEventStatus**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetEventStatus.html) — Retrieve the status of an event object

To query the state of an event from the host, call:

```c
// Provided by VK_VERSION_1_0
VkResult vkGetEventStatus(
    VkDevice device,
    VkEvent event);
```

## Parameters

- `device` is the logical device that owns the event.
- `event` is the handle of the event to query.

## Description

Upon success, `vkGetEventStatus` returns the state of the event object with the following return codes:

| Status | Meaning |
|---|---|
| [VK\_EVENT\_SET](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) | The event specified by `event` is signaled. |
| [VK\_EVENT\_RESET](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) | The event specified by `event` is unsignaled. |

Table 1. Event Object Status Codes

If a `vkCmdSetEvent` or `vkCmdResetEvent` command is in a command buffer that is in the [pending state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-lifecycle), then the value returned by this command **may** immediately be out of date.

The state of an event **can** be updated by the host. The state of the event is immediately changed, and subsequent calls to `vkGetEventStatus` will return the new state. If an event is already in the requested state, then updating it to the same state has no effect.

### Valid Usage

- `event` **must** not have been created with [VK\_EVENT\_CREATE\_DEVICE\_ONLY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkEventCreateFlagBits.html)

### Return Codes

On success, this command returns

`VK_EVENT_RESET`, `VK_EVENT_SET`

On failure, this command returns

`VK_ERROR_DEVICE_LOST`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkEvent](https://docs.vulkan.org/refpages/latest/refpages/source/VkEvent.html)
