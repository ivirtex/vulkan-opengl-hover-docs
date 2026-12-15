[**VkFullScreenExclusiveEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkFullScreenExclusiveEXT.html) — Hint values an application can specify affecting full-screen transition behavior

Possible values of `VkSurfaceFullScreenExclusiveInfoEXT`::`fullScreenExclusive` are:

```c
// Provided by VK_EXT_full_screen_exclusive
typedef enum VkFullScreenExclusiveEXT {
    VK_FULL_SCREEN_EXCLUSIVE_DEFAULT_EXT = 0,
    VK_FULL_SCREEN_EXCLUSIVE_ALLOWED_EXT = 1,
    VK_FULL_SCREEN_EXCLUSIVE_DISALLOWED_EXT = 2,
    VK_FULL_SCREEN_EXCLUSIVE_APPLICATION_CONTROLLED_EXT = 3,
} VkFullScreenExclusiveEXT;
```

## Description

- [VK\_FULL\_SCREEN\_EXCLUSIVE\_DEFAULT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFullScreenExclusiveEXT.html) specifies that the implementation **should** determine the appropriate full-screen method by whatever means it deems appropriate.
- [VK\_FULL\_SCREEN\_EXCLUSIVE\_ALLOWED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFullScreenExclusiveEXT.html) specifies that the implementation **may** use full-screen exclusive mechanisms when available. Such mechanisms **may** result in better performance and/or the availability of different presentation capabilities, but **may** require a more disruptive transition during swapchain initialization, first presentation and/or destruction.
- [VK\_FULL\_SCREEN\_EXCLUSIVE\_DISALLOWED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFullScreenExclusiveEXT.html) specifies that the implementation **should** avoid using full-screen mechanisms which rely on disruptive transitions.
- [VK\_FULL\_SCREEN\_EXCLUSIVE\_APPLICATION\_CONTROLLED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFullScreenExclusiveEXT.html) specifies that the application will manage full-screen exclusive mode by using the [vkAcquireFullScreenExclusiveModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkAcquireFullScreenExclusiveModeEXT.html) and [vkReleaseFullScreenExclusiveModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkReleaseFullScreenExclusiveModeEXT.html) commands.

## See Also

[VK\_EXT\_full\_screen\_exclusive](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_full_screen_exclusive.html), [VkSurfaceFullScreenExclusiveInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceFullScreenExclusiveInfoEXT.html)
