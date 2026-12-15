[**MTLTexture_id**](https://docs.vulkan.org/refpages/latest/refpages/source/MTLTexture_id.html) — Metal MTLTexture type reference

The type `id<MTLTexture>` is defined in Apple’s Metal framework, but to remove an unnecessary compile time dependency, an incomplete type definition of [MTLTexture\_id](https://docs.vulkan.org/refpages/latest/refpages/source/MTLTexture_id.html) is provided in the Vulkan headers:

```c
// Provided by VK_EXT_metal_objects
#ifdef __OBJC__
@protocol MTLTexture;
typedef __unsafe_unretained id<MTLTexture> MTLTexture_id;
#else
typedef void* MTLTexture_id;
#endif
```

## See Also

[VK\_EXT\_metal\_objects](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_metal_objects.html)
