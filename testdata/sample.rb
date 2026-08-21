# File documentation

# NOTE: This fixture intentionally includes several Ruby comment forms.
module SampleApp
  # Public configuration shared by the sample objects.
  DEFAULT_GREETING = "Hello"

  # A small service used by the CLI fixture and parser tests.
  class Greeter
    # TODO: improve this greeting
    def hello(name) # NOTE: inline context
      "#{DEFAULT_GREETING} #{name}"
    end

    # Returns a greeting after normalizing the supplied name.
    # FIXME: decide whether blank names should raise an error.
    def normalized_hello(name)
      cleaned = name.to_s.strip # Keep the source context near this comment.
      hello(cleaned)
    end

    # Converts a list of names into greeting strings.
    def greet_all(names)
      names.map do |name|
        # NOTE: this block comment belongs to the map body.
        normalized_hello(name)
      end
    end

    private

    # Internal formatting hook used by subclasses.
    def format_name(name)
      name.capitalize
    end
  end

  # A subclass demonstrates nested symbol association.
  class LoudGreeter < Greeter
    # TODO: make the capitalization strategy configurable.
    def hello(name)
      super(format_name(name)).upcase
    end
  end

  # Module-level helper for callers that do not need an object.
  def self.default(name = "world")
    Greeter.new.hello(name)
  end
end

=begin
This is a top-level block comment.
It should be emitted as one comment block.
TODO: preserve its line range.
=end

# A constant assignment with an inline comment.
SAMPLE_OPTIONS = { verbose: true } # NOTE: options are intentionally simple

begin
  # ERROR: this branch is only a parser fixture.
  raise "fixture error" if ENV["SAMPLE_FAIL"]
rescue StandardError => error
  # FIXME: expose structured error information in a future version.
  warn(error.message)
end
class Greeter
  # TODO: improve this greeting
  def hello(name) # NOTE: inline context
    "Hello #{name}"
  end

  =begin
  FIXME: this block needs review
  =end
end
