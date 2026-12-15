[**vkGetPhysicalDeviceScreenPresentationSupportQNX**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceScreenPresentationSupportQNX.html) — Query physical device for presentation to QNX Screen

To determine whether a queue family of a physical device supports presentation to a QNX Screen compositor, call:

```c
// Provided by VK_QNX_screen_surface
VkBool32 vkGetPhysicalDeviceScreenPresentationSupportQNX(
    VkPhysicalDevice physicalDevice,
    uint32_t queueFamilyIndex,
    struct _screen_window* window);
```

## Parameters

- `physicalDevice` is the physical device.
- `queueFamilyIndex` is the queue family index.
- `window` is the QNX Screen `window` object.

## Description

This platform-specific function **can** be called prior to creating a surface.

### Valid Usage

- `queueFamilyIndex` **must** be less than `pQueueFamilyPropertyCount` returned by `vkGetPhysicalDeviceQueueFamilyProperties` for the given `physicalDevice`

## See Also

[VK\_QNX\_screen\_surface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QNX_screen_surface.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html)
