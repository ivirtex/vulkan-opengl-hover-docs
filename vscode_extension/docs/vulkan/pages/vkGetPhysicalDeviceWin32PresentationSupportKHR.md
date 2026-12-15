[**vkGetPhysicalDeviceWin32PresentationSupportKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceWin32PresentationSupportKHR.html) — Query queue family support for presentation on a Win32 display

To determine whether a queue family of a physical device supports presentation to the Microsoft Windows desktop, call:

```c
// Provided by VK_KHR_win32_surface
VkBool32 vkGetPhysicalDeviceWin32PresentationSupportKHR(
    VkPhysicalDevice physicalDevice,
    uint32_t queueFamilyIndex);
```

## Parameters

- `physicalDevice` is the physical device.
- `queueFamilyIndex` is the queue family index.

## Description

This platform-specific function **can** be called prior to creating a surface.

### Valid Usage

- `queueFamilyIndex` **must** be less than `pQueueFamilyPropertyCount` returned by `vkGetPhysicalDeviceQueueFamilyProperties` for the given `physicalDevice`

## See Also

[VK\_KHR\_win32\_surface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_win32_surface.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html)
